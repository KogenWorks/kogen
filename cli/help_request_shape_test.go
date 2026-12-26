package main

import (
	"strings"
	"testing"
)

func TestIntentShapeHelpStatesRequestShape(t *testing.T) {
	want := "\nArguments: slug: Intent name; file: request, answers or correction, or - for stdin. A request states Problem, Need (including what stays unchanged) and numbered Acceptance checks that fail today.\n"
	if got := commandHelp("intent shape"); !strings.Contains(got, want) {
		t.Fatalf("got page %q, want the line %q", got, want)
	}
}
