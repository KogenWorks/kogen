package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestInitHookKeepsIntentsOutOfCodeCommits(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repo := initE2ERepo(t, "version: 1\n", nil)
	if err := installIntentsHook(repo, io.Discard); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, repo, ".kogen/intents/greeting/intent.md", "# Greeting\n")
	writeTestFile(t, repo, "app.txt", "hello\n")
	gitExec(t, repo, "add", "-A")
	gitExec(t, repo, "commit", "-qm", "code")
	if got, want := gitExec(t, repo, "show", "--name-only", "--format=", "HEAD"), "app.txt"; got != want {
		t.Fatalf("committed paths: got %q, want %q", got, want)
	}
	if got, want := gitExec(t, repo, "status", "--porcelain", "--untracked-files=all"), "?? .kogen/intents/greeting/intent.md"; got != want {
		t.Fatalf("status: got %q, want %q", got, want)
	}
}

func TestInitHookLeavesACommonHooksFolderAlone(t *testing.T) {
	hooks := t.TempDir()
	config := filepath.Join(t.TempDir(), "gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	repo := initE2ERepo(t, "version: 1\n", nil)
	gitExec(t, repo, "config", "--file", config, "core.hooksPath", hooks)
	t.Setenv("GIT_CONFIG_GLOBAL", config)
	var warnings bytes.Buffer
	if err := installIntentsHook(repo, &warnings); err != nil {
		t.Fatal(err)
	}
	if got, want := warnings.String(), "kogen: core.hooksPath is set to "+hooks+", so no hook was added to keep .kogen/intents/ out of commits; add `git reset -q -- .kogen/intents` to your pre-commit hook\n"; got != want {
		t.Fatalf("warning: got %q, want %q", got, want)
	}
	added, err := os.ReadDir(hooks)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(added), 0; got != want {
		t.Fatalf("files in the common hooks folder: got %d, want %d", got, want)
	}
}
