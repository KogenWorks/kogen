package main

import (
	"os"
	"strings"
	"time"
)

// The steps compile this file into a private copy of cli only. STEP_LIMIT_FAULT selects the one
// fault of a run; without it the copy behaves as the checkout does.

// faultApprove runs in the kogen binary before its normal work, in the root of the fixture project.
// It removes the retained readiness when an approval names the hash, so after the card and before
// the approval looks for it.
func faultApprove(args []string) {
	if os.Getenv("STEP_LIMIT_FAULT") != "the steps run again" || len(args) < 4 ||
		args[0] != "intent" || args[1] != "approve" || strings.HasPrefix(args[3], "-") {
		return
	}
	if err := os.Remove(".kogen/local/readiness/goose-labels-go.json"); err != nil {
		panic(err)
	}
}

// faultElapsed is how long the test helper says a kogen command took.
func faultElapsed(d time.Duration) time.Duration {
	if os.Getenv("STEP_LIMIT_FAULT") == "the card stays within the limit" {
		return time.Second
	}
	return d
}
