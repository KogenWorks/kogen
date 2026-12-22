package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
)

func TestRecheckCustodyDoesNotFollowOtherRecord(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".kogen", "local", "shaping", "fixture")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, "events.ndjson")
	other := filepath.Join(t.TempDir(), "events.ndjson")
	if err := os.WriteFile(other, []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, name); err != nil {
		t.Fatal(err)
	}
	if localRecheckCustody(root, name) {
		t.Fatal("accepted another checkout's record")
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if !localRecheckCustody(root, name) {
		t.Fatal("rejected local record")
	}
}

func TestRecheckRejectsNullCustodyLine(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	cmd := exec.Command("git", "clone", "-q", "--shared", "--no-checkout", "..", root)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git clone: %v: %s", err, out)
	}
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(".kogen/project.yaml", "version: 1\n")
	write(".kogen/intents/fixture/intent.md", "# Fixture draft\n\nSlug: fixture\nModel: not applicable — fixture\nAcceptance:\n- .kogen/intents/fixture/acceptance.feature\n\nFixture.\n\n## Decisions\n- This is a fixture. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n")
	write(".kogen/intents/fixture/acceptance.feature", "Feature: Fixture draft\n  Scenario: Fixture\n    Then the fixture holds\n")
	hash, err := shape.RecheckDraftHash(root, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("git", "-C", root, "rev-parse", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	static := fmt.Sprintf("{\"event\":\"static_checks\",\"head\":%q,\"sha256\":%q}", strings.TrimSpace(string(out)), hash)
	for _, tc := range []struct{ name, lines, detail string }{
		{"before", "null\n" + static + "\n{\"event\":\"session_end\"}\n", "unreadable retained custody"},
		{"between", static + "\n  null  \n{\"event\":\"session_end\"}\n", "unreadable retained custody"},
		{"empty", "", "incomplete retained custody"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(".kogen/local/shaping/fixture/events.ndjson", tc.lines)
			_, err := recheck(context.Background(), sys.New(), root, "fixture", "contract_review", "")
			var got *sys.Error
			if !errors.As(err, &got) {
				t.Fatalf("expected *sys.Error; received %v", err)
			}
			if got.Class != "intent" || got.Reason != "recheck_unavailable" || got.Detail != tc.detail+"\n  gate: contract_review" || got.Exit != 3 {
				t.Fatalf("unexpected recheck error: %#v; expected intent/recheck_unavailable %s with gate and exit 3", got, tc.detail)
			}
		})
	}
}
