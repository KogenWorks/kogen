package claudecode

import (
	"os"
	"testing"
)

func TestAcceptanceResolveRealPath(t *testing.T) {
	input := os.Getenv("KOGEN_ACCEPTANCE_RESOLVE_REAL_INPUT")
	want := os.Getenv("KOGEN_ACCEPTANCE_RESOLVE_REAL_WANT")
	if input == "" || want == "" {
		t.Fatal("got empty input or expectation, want two fixture paths")
	}
	if got := resolveReal(input); got != want {
		t.Errorf("resolveReal path mismatch: got %q, want %q", got, want)
	}
}
