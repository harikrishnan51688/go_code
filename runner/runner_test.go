package runner_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"coderunner/runner"
)

// ---- CategoryOf --------------------------------------------------------

func TestCategoryOf_KnownLanguages(t *testing.T) {
	cases := []struct {
		lang string
		want runner.Category
	}{
		{runner.LangPython, runner.CategoryInterpreted},
		{runner.LangBash, runner.CategoryInterpreted},
		{runner.LangNode, runner.CategoryInterpreted},
		{runner.LangC, runner.CategoryCompiled},
		{runner.LangCPP, runner.CategoryCompiled},
		{runner.LangJava, runner.CategoryCompiled},
	}
	for _, tc := range cases {
		got, err := runner.CategoryOf(tc.lang)
		if err != nil {
			t.Errorf("CategoryOf(%q) unexpected error: %v", tc.lang, err)
		}
		if got != tc.want {
			t.Errorf("CategoryOf(%q) = %q, want %q", tc.lang, got, tc.want)
		}
	}
}

func TestCategoryOf_Unknown(t *testing.T) {
	_, err := runner.CategoryOf("cobol")
	if err == nil {
		t.Error("expected error for unknown language, got nil")
	}
}

// ---- Execute: interpreted ----------------------------------------------

func TestExecute_Python(t *testing.T) {
	res := runner.Execute(context.Background(), runner.LangPython, `print("hello from python")`)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from python")
}

func TestExecute_Bash(t *testing.T) {
	res := runner.Execute(context.Background(), runner.LangBash, `echo "hello from bash"`)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from bash")
}

func TestExecute_Node(t *testing.T) {
	res := runner.Execute(context.Background(), runner.LangNode, `console.log("hello from node")`)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from node")
}

func TestExecute_PythonRuntimeError(t *testing.T) {
	res := runner.Execute(context.Background(), runner.LangPython, `raise ValueError("boom")`)
	if res.ExitCode == 0 {
		t.Error("expected non-zero exit code for runtime error")
	}
	if !strings.Contains(res.Stderr, "ValueError") {
		t.Errorf("expected stderr to mention ValueError, got: %s", res.Stderr)
	}
}

// ---- Execute: compiled -------------------------------------------------

func TestExecute_C(t *testing.T) {
	code := `#include <stdio.h>
int main() { printf("hello from c\n"); return 0; }`
	res := runner.Execute(context.Background(), runner.LangC, code)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from c")
}

func TestExecute_CPP(t *testing.T) {
	code := `#include <iostream>
int main() { std::cout << "hello from cpp" << std::endl; return 0; }`
	res := runner.Execute(context.Background(), runner.LangCPP, code)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from cpp")
}

func TestExecute_Java(t *testing.T) {
	code := `public class Main {
    public static void main(String[] args) {
        System.out.println("hello from java");
    }
}`
	res := runner.Execute(context.Background(), runner.LangJava, code)
	assertExitCode(t, res, 0)
	assertStdout(t, res, "hello from java")
}

func TestExecute_C_CompileError(t *testing.T) {
	res := runner.Execute(context.Background(), runner.LangC, `this is not valid c`)
	if res.ExitCode == 0 {
		t.Error("expected non-zero exit code for compile error")
	}
	if !strings.Contains(res.Stderr, "compilation failed") {
		t.Errorf("expected 'compilation failed' in stderr, got: %s", res.Stderr)
	}
}

func TestExecute_UnsupportedLanguage(t *testing.T) {
	res := runner.Execute(context.Background(), "ruby", `puts "hi"`)
	if res.ExitCode == 0 {
		t.Error("expected non-zero exit for unsupported language")
	}
}

// ---- RunHandler --------------------------------------------------------

func TestRunHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/run", nil)
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("want 405, got %d", w.Code)
	}
}

func TestRunHandler_MissingLanguage(t *testing.T) {
	body := `{"code":"print(1)"}`
	req := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestRunHandler_EmptyCode(t *testing.T) {
	body := `{"language":"python","code":""}`
	req := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestRunHandler_UnsupportedLanguage(t *testing.T) {
	body := `{"language":"ruby","code":"puts 1"}`
	req := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestRunHandler_SuccessPython(t *testing.T) {
	body := `{"language":"python","code":"print(42)"}`
	req := httptest.NewRequest(http.MethodPost, "/run", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d — body: %s", w.Code, w.Body.String())
	}
	var resp runner.RunResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.ExitCode != 0 {
		t.Errorf("want exit_code 0, got %d", resp.ExitCode)
	}
	if !strings.Contains(resp.Stdout, "42") {
		t.Errorf("want stdout to contain '42', got: %s", resp.Stdout)
	}
}

func TestRunHandler_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/run", strings.NewReader("{bad json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	runner.RunHandler(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---- Helpers -----------------------------------------------------------

func assertExitCode(t *testing.T, res runner.RunResponse, want int) {
	t.Helper()
	if res.ExitCode != want {
		t.Errorf("exit_code: want %d, got %d\nstderr: %s", want, res.ExitCode, res.Stderr)
	}
}

func assertStdout(t *testing.T, res runner.RunResponse, contains string) {
	t.Helper()
	if !strings.Contains(res.Stdout, contains) {
		t.Errorf("stdout: want %q in %q", contains, res.Stdout)
	}
}