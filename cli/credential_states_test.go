package main

import (
	"os"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestRoleStatesLine(t *testing.T) {
	home := t.TempDir()
	if got := roleStatesLine(home, "", "review", project.Role{Provider: "chatgpt", Model: "g"}, false); got != "states role review (chatgpt, g): none" {
		t.Fatal(got)
	}
	if got := roleStatesLine(home, "", "build", project.Role{Provider: "anthropic", Model: "claude-sonnet-5-5"}, true); got != "states role build (anthropic, claude-sonnet-5-5): key saved" {
		t.Fatal(got)
	}
}

func TestRoleVerifiedReadsOnlyTheQualificationTable(t *testing.T) {
	docs := "# Providers\n\n| Provider | Account | Roles verified | Built | Setup |\n| --- | --- | --- | --- | --- |\n" +
		"| `chatgpt` | x | Shape: verified (`spec/a.md`); Build: not qualified; Review: verified (`spec/a.md`) | Built in | s |\n" +
		"| `anthropic` | x | Shape: not qualified; Build: not qualified; Review: not qualified | Built in | s |\n\n" +
		"experimental: Build verified with Claude Review\n"
	for _, c := range []struct {
		provider, role string
		want           bool
	}{
		{"chatgpt", "shape", true}, {"chatgpt", "build", false}, {"chatgpt", "review", true},
		{"anthropic", "build", false},
	} {
		if got := roleVerifiedIn(docs, c.provider, c.role); got != c.want {
			t.Errorf("%s %s: got %v", c.provider, c.role, got)
		}
	}
	if roleVerifiedIn("", "chatgpt", "shape") {
		t.Error("a missing file verifies a role")
	}
	// The shipped table: chatgpt Build is verified, anthropic's build role is not.
	shipped, err := os.ReadFile("../docs/providers.md")
	if err != nil {
		t.Fatal(err)
	}
	if !roleVerifiedIn(string(shipped), "chatgpt", "build") || roleVerifiedIn(string(shipped), "anthropic", "build") {
		t.Error("the shipped table is read wrongly")
	}
	if shippedDocs(t.TempDir()) != "" {
		t.Error("docs found in an empty install root")
	}
}

func TestProviderStatesLines(t *testing.T) {
	home := t.TempDir()
	lines := providerStates(home, []string{
		"chatgpt: signed in (a@b.c)",
		"anthropic: not signed in",
		"claude-code: token saved (not verified)",
	})
	want := []string{
		"states chatgpt: key saved",
		"states anthropic: none",
		"states claude-code: key saved",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s", strings.Join(lines, "\n"))
	}
	if !keySavedStatus("managed access snapshot fresh (local status only)") || keySavedStatus("saved key has no origin; log in again") {
		t.Fatal("key saved status wrongly derived")
	}
}

func TestLabelsMatchTheDocsSection(t *testing.T) {
	shipped, err := os.ReadFile("../docs/providers.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []string{labelKeySaved, labelRoleVerified} {
		if !strings.Contains(string(shipped), "- `"+l+"` means ") {
			t.Errorf("docs/providers.md does not define %q", l)
		}
	}
}
