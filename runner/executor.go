package runner

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const execTimeout = 10 * time.Second

// Execute runs the given code in the given language and returns a RunResponse.
func Execute(ctx context.Context, lang, code string) RunResponse {
	cat, err := CategoryOf(lang)
	if err != nil {
		return errorResponse(lang, "", 1, err.Error())
	}

	ctx, cancel := context.WithTimeout(ctx, execTimeout)
	defer cancel()

	switch cat {
	case CategoryInterpreted:
		return runInterpreted(ctx, lang, code)
	case CategoryCompiled:
		return runCompiled(ctx, lang, code)
	default:
		return errorResponse(lang, cat, 1, "unknown category")
	}
}

// ---- Interpreted -------------------------------------------------------

func runInterpreted(ctx context.Context, lang, code string) RunResponse {
	var cmd *exec.Cmd

	switch lang {
	case LangPython:
		cmd = exec.CommandContext(ctx, "python3", "-c", code)
	case LangBash:
		cmd = exec.CommandContext(ctx, "bash", "-c", code)
	case LangNode:
		cmd = exec.CommandContext(ctx, "node", "-e", code)
	default:
		return errorResponse(lang, CategoryInterpreted, 1, ErrUnsupportedLanguage.Error())
	}

	return runCmd(lang, CategoryInterpreted, cmd)
}

// ---- Compiled ----------------------------------------------------------

func runCompiled(ctx context.Context, lang, code string) RunResponse {
	dir, err := os.MkdirTemp("", "coderunner-*")
	if err != nil {
		return errorResponse(lang, CategoryCompiled, 1, "failed to create temp dir: "+err.Error())
	}
	defer os.RemoveAll(dir)

	switch lang {
	case LangC:
		return buildAndRunC(ctx, lang, code, dir)
	case LangCPP:
		return buildAndRunCPP(ctx, lang, code, dir)
	case LangJava:
		return buildAndRunJava(ctx, lang, code, dir)
	default:
		return errorResponse(lang, CategoryCompiled, 1, ErrUnsupportedLanguage.Error())
	}
}

func buildAndRunC(ctx context.Context, lang, code, dir string) RunResponse {
	src := filepath.Join(dir, "main.c")
	bin := filepath.Join(dir, "main")

	if err := os.WriteFile(src, []byte(code), 0600); err != nil {
		return errorResponse(lang, CategoryCompiled, 1, err.Error())
	}

	if res := compile(ctx, lang, "gcc", "-o", bin, src); res != nil {
		return *res
	}
	return runCmd(lang, CategoryCompiled, exec.CommandContext(ctx, bin))
}

func buildAndRunCPP(ctx context.Context, lang, code, dir string) RunResponse {
	src := filepath.Join(dir, "main.cpp")
	bin := filepath.Join(dir, "main")

	if err := os.WriteFile(src, []byte(code), 0600); err != nil {
		return errorResponse(lang, CategoryCompiled, 1, err.Error())
	}

	if res := compile(ctx, lang, "g++", "-o", bin, src); res != nil {
		return *res
	}
	return runCmd(lang, CategoryCompiled, exec.CommandContext(ctx, bin))
}

func buildAndRunJava(ctx context.Context, lang, code, dir string) RunResponse {
	// Java requires the public class name to match the filename.
	// We always name the class "Main".
	src := filepath.Join(dir, "Main.java")

	if err := os.WriteFile(src, []byte(code), 0600); err != nil {
		return errorResponse(lang, CategoryCompiled, 1, err.Error())
	}

	if res := compile(ctx, lang, "javac", src); res != nil {
		return *res
	}
	cmd := exec.CommandContext(ctx, "java", "-cp", dir, "Main")
	return runCmd(lang, CategoryCompiled, cmd)
}

// ---- Helpers -----------------------------------------------------------

// compile runs a compiler command and returns a *RunResponse only on failure.
func compile(ctx context.Context, lang string, name string, args ...string) *RunResponse {
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		res := errorResponse(lang, CategoryCompiled, exitCode(err),
			fmt.Sprintf("compilation failed:\n%s", stderr.String()))
		return &res
	}
	return nil
}

func runCmd(lang string, cat Category, cmd *exec.Cmd) RunResponse {
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	code := 0
	if err != nil {
		code = exitCode(err)
	}

	return RunResponse{
		Language: lang,
		Category: cat,
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: code,
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return 1
}

func errorResponse(lang string, cat Category, code int, msg string) RunResponse {
	return RunResponse{
		Language: string(lang),
		Category: cat,
		Stderr:   msg,
		ExitCode: code,
	}
}