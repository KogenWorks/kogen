package main

import (
	"io"
	"testing"
)

func TestInitHookKeepsIntentsOutOfCodeCommits(t *testing.T) {
	t.Parallel()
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
