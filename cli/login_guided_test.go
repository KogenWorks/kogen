package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
)

const guidedModels = "models:\n  shape:\n    provider: chatgpt\n    model: gpt-6.1-sol\n    effort: low\n  build:\n    provider: chatgpt\n    model: gpt-6.1-terra\n    effort: high\n  review:\n    provider: chatgpt\n    model: gpt-6.1-terra\n    effort: medium\n"

// guidedRun runs the guided login in a temp project and home with the typed lines as input.
func guidedRun(t *testing.T, models string, typed string) (project, home, out string, err error) {
	t.Helper()
	project, home = t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	if models != "" {
		if err := os.MkdirAll(filepath.Join(project, ".kogen"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, ".kogen", "models.yaml"), []byte(models), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, werr := os.Getwd()
	if werr != nil {
		t.Fatal(werr)
	}
	if werr := os.Chdir(project); werr != nil {
		t.Fatal(werr)
	}
	t.Cleanup(func() { os.Chdir(old) })
	var buf strings.Builder
	s := sys.New()
	s.Stdout = &buf
	err = loginGuided(s, provider.NewClient("kogen test"), provider.Input{Reader: strings.NewReader(typed)})
	return project, home, buf.String(), err
}

func TestGuidedRefusesAnUnknownChoice(t *testing.T) {
	_, home, out, err := guidedRun(t, guidedModels, "7\n")
	if err == nil || !strings.Contains(err.Error(), "not one of the choices") && !strings.Contains(sysText(err), "not one of the choices") {
		t.Fatalf("err = %v, out %s", err, out)
	}
	if _, err := os.Stat(filepath.Join(home, ".kogen")); !os.IsNotExist(err) {
		t.Fatalf("home touched: %v", err)
	}
}

func sysText(err error) string {
	if e, ok := sys.AsError(err); ok {
		return e.Render()
	}
	return ""
}

func TestGuidedOffersOnlySupportedAccounts(t *testing.T) {
	_, home, out, err := guidedRun(t, guidedModels, "4\n")
	if err == nil {
		t.Fatalf("expected refusal for choice 4, out %s", out)
	}
	want := "1) ChatGPT\n2) Claude subscription\n3) Anthropic API key\n"
	if !strings.Contains(out, want) {
		t.Fatalf("got menu:\n%s\nwant substring:\n%s", out, want)
	}
	for _, removed := range []string{"SuperGrok", "Advanced setup", "openai-compatible", "messages-compatible"} {
		if strings.Contains(out, removed) {
			t.Fatalf("removed choice %q appeared in menu:\n%s", removed, out)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".kogen")); !os.IsNotExist(err) {
		t.Fatalf("home touched: %v", err)
	}
}

func TestLoginWithoutProviderIsRefusedOffATerminal(t *testing.T) {
	old := interactiveLogin
	t.Cleanup(func() { interactiveLogin = old })
	interactiveLogin = func() bool { return false }
	if code := run([]string{"provider", "login"}, func() (string, error) { t.Fatal("runtime lookup"); return "", nil }); code != 2 {
		t.Fatalf("exit %d, want 2", code)
	}
}
