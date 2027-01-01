package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const handlersPath = "../test/acceptance/support/handlers.js"

type helpPage struct {
	name, constant string
}

var helpPageList = []helpPage{
	{"top", "topHelp"},
	{"intent", "intentHelp"},
	{"provider", "providerHelp"},
}

func printedHelpPages() map[string]string {
	return map[string]string{
		"top":      pageOf(parse(nil)),
		"intent":   pageOf(parse([]string{"intent"})),
		"provider": pageOf(parse([]string{"provider"})),
	}
}

func pageOf(_ *invocation, page string, _ *usageError) string { return page }

func handlersConstant(js string, p helpPage) (string, error) {
	opening := "const " + p.constant + " = `"
	n := strings.Count(js, opening)
	if n == 0 {
		return "", fmt.Errorf("page %s: no constant %s in handlers.js", p.name, p.constant)
	}
	if n > 1 {
		return "", fmt.Errorf("page %s: %d constants %s in handlers.js, want exactly one", p.name, n, p.constant)
	}
	rest := js[strings.Index(js, opening)+len(opening):]
	end := strings.Index(rest, "`")
	if end < 0 {
		return "", fmt.Errorf("page %s: the constant %s in handlers.js has no closing backtick", p.name, p.constant)
	}
	return strings.ReplaceAll(rest[:end], `\n`, "\n"), nil
}

func firstDifference(printed, other string) string {
	if printed == other {
		return ""
	}
	a, b := strings.SplitAfter(printed, "\n"), strings.SplitAfter(other, "\n")
	for i := 0; ; i++ {
		switch {
		case i >= len(a) && i >= len(b):
			return ""
		case i >= len(a):
			return fmt.Sprintf("line %d: printed page has no more lines, document has %q", i+1, b[i])
		case i >= len(b):
			return fmt.Sprintf("line %d: printed page has %q, document has no more lines", i+1, a[i])
		case a[i] != b[i]:
			return fmt.Sprintf("line %d: printed page has %q, document has %q", i+1, a[i], b[i])
		}
	}
}

func helpPageErrors(printed map[string]string, handlers string) []error {
	var errs []error
	for _, p := range helpPageList {
		if value, err := handlersConstant(handlers, p); err != nil {
			errs = append(errs, err)
		} else if d := firstDifference(printed[p.name], value); d != "" {
			errs = append(errs, fmt.Errorf("page %s differs from %s in handlers.js: %s", p.name, p.constant, d))
		}
	}
	return errs
}

func joinErrors(errs []error) string {
	var parts []string
	for _, e := range errs {
		parts = append(parts, e.Error())
	}
	return strings.Join(parts, "\n")
}

func wantOneError(t *testing.T, errs []error, parts ...string) {
	t.Helper()
	if len(errs) != 1 {
		t.Fatalf("got %d errors, want exactly 1:\n%s", len(errs), joinErrors(errs))
	}
	for _, part := range parts {
		if !strings.Contains(errs[0].Error(), part) {
			t.Errorf("error %q lacks %q", errs[0].Error(), part)
		}
	}
}

func fixtureHandlers(printed map[string]string) string {
	var b strings.Builder
	for _, p := range helpPageList {
		b.WriteString("const " + p.constant + " = `" + strings.ReplaceAll(printed[p.name], "\n", `\n`) + "`;\n")
	}
	return b.String()
}

const providerLoginLine = "  login              On an interactive terminal, ask which account to use and guide the sign-in\n"

func TestPrintedHelpPagesMatchHandlers(t *testing.T) {
	handlers, err := os.ReadFile(handlersPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range helpPageErrors(printedHelpPages(), string(handlers)) {
		t.Error(err)
	}
}

func TestHelpPageComparisonRejectsDriftInHandlers(t *testing.T) {
	printed := printedHelpPages()
	handlers := fixtureHandlers(printed)
	if errs := helpPageErrors(printed, handlers); len(errs) != 0 {
		t.Fatalf("fixtures built from the printed pages are rejected:\n%s", joinErrors(errs))
	}
	if !strings.Contains(printed["provider"], providerLoginLine) {
		t.Fatalf("the printed provider page lacks the login line %q", providerLoginLine)
	}

	loginText := strings.TrimSuffix(providerLoginLine, "\n")
	escaped := strings.ReplaceAll(providerLoginLine, "\n", `\n`)
	drifted := strings.Replace(handlers, escaped, "", 1)
	wantOneError(t, helpPageErrors(printed, drifted), "page provider", "providerHelp", loginText)
}

func TestHelpPageComparisonRejectsMissingConstant(t *testing.T) {
	printed := printedHelpPages()
	wantOneError(t, helpPageErrors(printed, strings.Replace(fixtureHandlers(printed), "const intentHelp = ", "const intentHelpGone = ", 1)), "page intent", "intentHelp")
}

func TestHelpPageComparisonRejectsMissingFinalLineEnd(t *testing.T) {
	printed := printedHelpPages()
	handlers := fixtureHandlers(printed)
	lastLine := "Logins belong to this machine, never to a repo."
	short := strings.Replace(handlers, lastLine+`\n`, lastLine, 1)
	if short == handlers {
		t.Fatal("fixture lacks the provider final line end")
	}
	wantOneError(t, helpPageErrors(printed, short), "page provider", "providerHelp", lastLine)
}
