package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The variable is for intent shape alone: project setup and acceptance commands that approve
// runs do not see it, even when the caller has it set.
func TestApproveDoesNotPassRequestIntentEnvToProjectCommands(t *testing.T) {
	record := func(command string) string {
		return `echo "` + command + `:[${KOGEN_SHAPE_REQUEST_INTENT-unset}]" >> '@AUX@/seen'`
	}
	c := buildApproveCLI(t, approveSpec{
		Setup:  []string{"sh setup.sh"},
		Accept: "sh accept.sh",
		Scripts: map[string]string{
			"setup.sh":  record("setup") + "\n",
			"accept.sh": record("accept") + "\ncp '@AUX@/green.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\n",
		},
		// The caller of kogen has the variable set; the helper strips only the parent's value.
		Env: []string{"KOGEN_SHAPE_REQUEST_INTENT=1"},
	})
	// Without a hash, approve prints the review card and asks for the approval (exit 5).
	if res := c.runContext(context.Background(), "intent", "approve", approveSlug); res.Exit != 5 {
		t.Fatalf("got exit %d, want 5 (the review card)\nstdout:\n%s\nstderr:\n%s", res.Exit, res.Stdout, res.Stderr)
	}
	seen, err := os.ReadFile(filepath.Join(c.Aux, "seen"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(seen))
	for _, want := range []string{"setup:[unset]", "accept:[unset]"} {
		if !slices.Contains(lines, want) {
			t.Errorf("got %q, want it to hold %q", lines, want)
		}
	}
	for _, line := range lines {
		if !strings.HasSuffix(line, ":[unset]") {
			t.Errorf("got %q, want the variable unset in every project command", line)
		}
	}
}
