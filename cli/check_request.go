package main

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/KogenAI/kogen-shaping/shape"
)

// The entries of `kogen intent check-request --json`: a line of the model-free request check, and
// a contradiction the model found. Every key is always printed, also when its text is empty.
type requestFinding struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type contradictionFinding struct {
	Kind   string    `json:"kind"`
	Lines  [2]int    `json:"lines"`
	Quotes [2]string `json:"quotes"`
	Why    string    `json:"why"`
}

// printRequestCheck writes the result of a request check that was made and returns its exit
// code: 0 with no finding, 5 with findings. The lines of the model-free check are indented as in
// the refusal `kogen intent shape` prints.
func printRequestCheck(w io.Writer, result shape.RequestTextResult, asJSON bool) int {
	code := 0
	if len(result.Findings)+len(result.Contradictions) > 0 {
		code = 5
	}
	if asJSON {
		findings := []any{}
		for _, text := range result.Findings {
			findings = append(findings, requestFinding{Kind: "request", Text: text})
		}
		for _, c := range result.Contradictions {
			findings = append(findings, contradictionFinding{Kind: "contradiction", Lines: [2]int{c.FirstLine, c.SecondLine}, Quotes: [2]string{c.First, c.Second}, Why: c.Why})
		}
		json.NewEncoder(w).Encode(map[string]any{"findings": findings})
		return code
	}
	if code == 0 {
		fmt.Fprintln(w, "No contradiction found in the request.")
	}
	for _, text := range result.Findings {
		fmt.Fprintf(w, "  %s\n", text)
	}
	for _, c := range result.Contradictions {
		fmt.Fprintf(w, "Contradiction in the request:\n  line %d: %s\n  line %d: %s\n  why: %s\n", c.FirstLine, c.First, c.SecondLine, c.Second, c.Why)
	}
	return code
}
