package main

import (
	"os"
	"testing"
	"time"
)

// TestBeforeApproveDeadlineSplitCLI is TestApproveDeadlineSplitCLI as it was before the change, up
// to the verdict on the card: two steps of six seconds under a limit of ten.
func TestBeforeApproveDeadlineSplitCLI(t *testing.T) {
	t.Parallel()
	c := buildApproveCLIShortBound(t, approveSpec{
		Setup:  []string{"sh ./setup.sh"},
		Accept: "sh ./accept.sh",
		Scripts: map[string]string{
			"setup.sh":  "#!/bin/sh\necho run >> '@AUX@/setup-runs'\necho 'npm ci (an owned wait, nothing is installed)'\nsleep 6\n",
			"accept.sh": "#!/bin/sh\necho run >> '@AUX@/accept-runs'\necho 'go build ./... (an owned wait, nothing is compiled)'\nsleep 6\ncp '@AUX@/green.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\n",
		},
	})
	card := c.card(2 * time.Minute)
	if card.Exit != 5 {
		t.Fatalf("card exit %d, want 5\n%s\n%s", card.Exit, card.Stdout, card.Stderr)
	}
}

// TestKeepShortBoundCLI keeps the kogen binary that testmain_test.go builds with the short limit.
func TestKeepShortBoundCLI(t *testing.T) {
	if err := copyExecutable(shortBoundCLI(t), os.Getenv("STEP_LIMIT_KEEP")); err != nil {
		t.Fatal(err)
	}
}
