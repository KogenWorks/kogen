package main

import "testing"

func TestIgnoredWorkingModelsStayOutOfGitAddAndTrackedOnesStay(t *testing.T) {
	t.Parallel()
	repo := initE2ERepo(t, "version: 1\n", map[string]string{".kogen/models/earlier/model.qnt": "module earlier {}\n"})
	for range 2 {
		if err := ignoreWorkingModelsInGit(repo); err != nil {
			t.Fatal(err)
		}
	}
	writeTestFile(t, repo, ".kogen/models/greeting/model.qnt", "module greeting {}\n")
	writeTestFile(t, repo, "spec/quint/greeting.qnt", "module greeting {}\n")
	gitExec(t, repo, "add", "-A")
	if got, want := gitExec(t, repo, "status", "--porcelain", "--untracked-files=all"), "A  spec/quint/greeting.qnt"; got != want {
		t.Fatalf("status: got %q, want %q", got, want)
	}
	if got, want := gitExec(t, repo, "ls-files", ".kogen/models"), ".kogen/models/earlier/model.qnt"; got != want {
		t.Fatalf("tracked models: got %q, want %q", got, want)
	}
}
