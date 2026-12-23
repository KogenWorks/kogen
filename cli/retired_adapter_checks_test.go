package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// These Intents tested the unused adapter copy by its path, so their acceptance stays retired.
func TestIntentsOfTheAdapterCopyHaveNoAcceptance(t *testing.T) {
	steps, err := os.ReadDir("../features/steps")
	if err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{
		"kogen-claudecode-redact-attached-headers",
		"kogen-claudecode-redact-dotted-assignments",
		"kogen-claudecode-redact-empty-secret",
		"kogen-redact-dotted-secret-names",
		"kogen-redact-user-and-proxy-flags",
		"claude-setup-token-output-contract",
		"claude-setup-token-parser-tests",
		"kogen-setup-token-ansi-escapes",
		"kogen-setup-token-two-byte-esc-v2",
		"claude-runtime-unsupported-platform-test",
		"claude-version-helper-contract-tests",
		"future-harness-check-is-due",
		"kogen-claudecode-update-utf8-truncate",
		"malformed-harness-read-tests",
		"bounded-stderr-persistence-tests",
		"claudecode-transcript-pruning-tests",
		"first-prompt-size-contract",
		"kogen-hook-dangling-link-real-parent",
		"simplify-kogen",
		"claude-runtime-use-snapshot-tests",
		"kogen-publish-claude-code-receipts-atomically",
		"k-consumes-executor-runtime-checks",
		"shipped-adapter-ignores-startup-events",
	} {
		t.Run(slug, func(t *testing.T) {
			var left []string
			feature := filepath.Join("../.kogen/intents", slug, "acceptance.feature")
			if _, err := os.Stat(feature); err == nil {
				left = append(left, feature)
			} else if !os.IsNotExist(err) {
				t.Fatal(err)
			}
			for _, entry := range steps {
				if strings.HasPrefix(entry.Name(), slug+"__") {
					left = append(left, "../features/steps/"+entry.Name())
				}
			}
			if len(left) != 0 {
				t.Errorf("files of retired acceptance: got %v, want none", left)
			}
		})
	}
}

// The driver of active-runtime-must-be-executable asks the adapter of kogen-executor which
// runtime is active. A build overlay compiles it inside cli without writing into the checkout.
func TestActiveRuntimeDriverUsesTheSharedAdapter(t *testing.T) {
	source, err := filepath.Abs("../features/steps/active-runtime-must-be-executable__driver/main.go")
	if err != nil {
		t.Fatal(err)
	}
	cli, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	const pkg = "acceptance_active_runtime"
	overlay, err := json.Marshal(map[string]any{"Replace": map[string]string{filepath.Join(cli, pkg, "main.go"): source}})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	overlayFile := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlayFile, overlay, 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(t *testing.T, name string, args ...string) []byte {
		t.Helper()
		out, err := exec.Command(name, args...).CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return out
	}
	driver := filepath.Join(dir, "driver")
	run(t, "go", "build", "-overlay", overlayFile, "-o", driver, "./"+pkg)

	imports := strings.Fields(string(run(t, "go", "list", "-overlay", overlayFile, "-f", `{{join .Imports "\n"}}`, "./"+pkg)))
	const shared, copied = "github.com/KogenAI/kogen-executor/executor/claudecode", "kogen/internal/claudecode"
	if !slices.Contains(imports, shared) || slices.Contains(imports, copied) {
		t.Errorf("imports: got %v, want %s and not %s", imports, shared, copied)
	}

	const adopted = "2.1.319"
	for _, tc := range []struct {
		name        string
		mode        os.FileMode
		wantAdopted bool
	}{
		{"executable", 0o755, true},
		{"not executable", 0o644, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			answer := func(action string) []string {
				t.Helper()
				var got []string
				if err := json.Unmarshal(run(t, driver, home, action), &got); err != nil {
					t.Fatal(err)
				}
				return got
			}
			layout := answer("layout")
			if len(layout) != 4 {
				t.Fatalf("layout: got %v, want root, compiled version, compiled path and active file", layout)
			}
			root, compiled, compiledPath, activeFile := layout[0], layout[1], layout[2], layout[3]
			if compiled == adopted {
				t.Fatalf("compiled version: got %s, want one other than the adopted %s", compiled, adopted)
			}
			path := filepath.Join(root, adopted, "claude")
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, activeFile), []byte(adopted+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("never started\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(path, tc.mode); err != nil {
				t.Fatal(err)
			}
			want := []string{compiled, compiledPath}
			if tc.wantAdopted {
				want = []string{adopted, path}
			}
			if got := answer("active"); !slices.Equal(got, want) {
				t.Errorf("active: got %v, want %v", got, want)
			}
		})
	}
}
