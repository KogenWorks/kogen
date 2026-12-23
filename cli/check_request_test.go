package main

import (
	"strings"
	"testing"

	"github.com/KogenAI/kogen-shaping/shape"
)

// TestRequestCheckJSONKeepsAnEmptyReason: a contradiction has the key why also when the model gave
// no reason.
func TestRequestCheckJSONKeepsAnEmptyReason(t *testing.T) {
	var out strings.Builder
	code := printRequestCheck(&out, shape.RequestTextResult{Contradictions: []shape.RequestContradiction{{First: "Keep A.", Second: "Drop A.", FirstLine: 1, SecondLine: 2}}}, true)
	want := `{"findings":[{"kind":"contradiction","lines":[1,2],"quotes":["Keep A.","Drop A."],"why":""}]}` + "\n"
	if code != 5 || out.String() != want {
		t.Fatalf("got exit %d, %q; want exit 5, %q", code, out.String(), want)
	}
}
