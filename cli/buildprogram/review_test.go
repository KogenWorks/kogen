package buildprogram

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-review/review"
)

const outlineFeature = "Feature: Integration fixture\n  Scenario Outline: Accepts <value>\n    Then the acceptance check passes\n    Examples:\n      | value |\n      | one   |\n      | two   |\n"

func TestApprovalCitingAScenarioOutlineTitleLands(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	feature := project.FeaturePath(testSlug)
	e.write(feature, outlineFeature)
	writeFile(t, filepath.Join(e.aux, "green.ndjson"), reportFor(t, feature, outlineFeature, "PASSED"), 0o644)
	e.approve()
	e.credentials()
	f := e.prov
	f.then(landScript(f)...)
	f.then(f.calls("submit_review", map[string]any{"verdict": "approve", "findings": []any{}, "requirements": []any{
		map[string]any{"requirement": "preserve app.txt fixture behavior", "evidence": "acceptance", "ref": "Accepts <value>", "met": true},
	}}))
	code, out := e.cli(buildKogen(t), "intent", "build", testSlug)
	if code != 0 {
		t.Fatalf("build exit %d, want 0: %s", code, out)
	}
	contains(t, "stdout", out, "landed "+testSlug+" ")
	eq(t, "committed", e.gitOut("show", "HEAD:app.txt"), "candidate")
	eq(t, "review requests", len(f.reviewRequests()), 1)
}

func TestDeletedEarlierIntentFileReachesTheReviewerAsPathAndStatusOnly(t *testing.T) {
	t.Parallel()
	const deletedFile = ".kogen/intents/earlier/notes.md"
	const deletedContent = "earlier-intent-content-sentinel"
	e := newEnv(t)
	e.write(deletedFile, deletedContent+"\n")
	e.run("git", "add", deletedFile)
	e.run("git", "commit", "-qm", "earlier Intent")
	intent := project.IntentMDPath(testSlug)
	e.write(intent, e.read(intent)+"\nThis change retires "+deletedFile+".\n")
	e.approve()
	e.credentials()
	f := e.prov
	f.then(f.calls("shell", map[string]any{"command": "rm " + deletedFile}))
	f.then(landScript(f)...)
	f.then(prose("Done."), submit(f, "approve"))
	code, out := e.cli(buildKogen(t), "intent", "build", testSlug)
	if code != 0 {
		t.Fatalf("build exit %d, want 0: %s", code, out)
	}
	eq(t, "deletion committed", e.gitOut("ls-tree", "-r", "--name-only", "HEAD", "--", deletedFile), "")
	reviews := f.reviewRequests()
	if len(reviews) == 0 {
		t.Fatal("got no review request, want one")
	}
	first := requestText(reviews[0])
	contains(t, "first review request", first, "--- "+deletedFile+" (deleted)")
	lacks(t, "first review request", first, deletedContent)
}

// reviewRequests are the provider requests of the reviewer, in order.
func (f *fakeProvider) reviewRequests() []map[string]any {
	var out []map[string]any
	for _, req := range f.requests() {
		if text := requestInstructions(req); text == review.ReviewerInstructions() {
			out = append(out, req)
		}
	}
	return out
}

// requestInstructions are the model's instructions: the request's own, or, for a model with
// prompt-cache support, the developer message that opens the input.
func requestInstructions(req map[string]any) string {
	if s, ok := req["instructions"].(string); ok {
		return s
	}
	items, _ := req["input"].([]any)
	if len(items) == 0 {
		return ""
	}
	dev, _ := items[0].(map[string]any)
	blocks, _ := dev["content"].([]any)
	if len(blocks) == 0 {
		return ""
	}
	text, _ := blocks[0].(map[string]any)["text"].(string)
	return text
}

// requestInput is the conversation of a request, without the developer message.
func requestInput(req map[string]any) []any {
	items, _ := req["input"].([]any)
	if _, ok := req["instructions"]; !ok && len(items) > 0 {
		return items[1:]
	}
	return items
}

func requestText(req map[string]any) string {
	b, _ := json.Marshal(requestInput(req))
	return string(b)
}

func submit(f *fakeProvider, verdict string, findings ...map[string]any) handler {
	list := []any{}
	for _, x := range findings {
		list = append(list, x)
	}
	return f.calls("submit_review", map[string]any{"verdict": verdict, "findings": list})
}

func finding(severity, message string) map[string]any {
	return map[string]any{"path": "app.txt", "line": 1, "severity": severity, "message": message}
}

func bigFile() string { return strings.Repeat("0123456789abcdef-line\n", 14_000) }
