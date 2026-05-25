// Package runner handles code execution for interpreted and compiled languages.
package runner

import "errors"

// Language identifiers supported by the runner.
const (
	LangPython = "python"
	LangBash   = "bash"
	LangNode   = "node"
	LangC      = "c"
	LangCPP    = "cpp"
	LangJava   = "java"
)

// Category classifies a language as interpreted or compiled.
type Category string

const (
	CategoryInterpreted Category = "interpreted"
	CategoryCompiled    Category = "compiled"
)

// RunRequest is the JSON body for POST /run.
type RunRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// RunResponse is the JSON response from POST /run.
type RunResponse struct {
	Language string   `json:"language"`
	Category Category `json:"category"`
	Stdout   string   `json:"stdout"`
	Stderr   string   `json:"stderr"`
	ExitCode int      `json:"exit_code"`
}

// Sentinel errors.
var (
	ErrUnsupportedLanguage = errors.New("unsupported language")
	ErrEmptyCode           = errors.New("code must not be empty")
	ErrWrongCategory       = errors.New("language does not match required category")
)

// langMeta holds metadata for each supported language.
type langMeta struct {
	category Category
}

var languages = map[string]langMeta{
	LangPython: {CategoryInterpreted},
	LangBash:   {CategoryInterpreted},
	LangNode:   {CategoryInterpreted},
	LangC:      {CategoryCompiled},
	LangCPP:    {CategoryCompiled},
	LangJava:   {CategoryCompiled},
}

// CategoryOf returns the category for a language, or an error if unknown.
func CategoryOf(lang string) (Category, error) {
	m, ok := languages[lang]
	if !ok {
		return "", ErrUnsupportedLanguage
	}
	return m.category, nil
}