package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	studioRuleR1Marker = "STUDIO_RULE_PIN_R1_FIXED_SENTINEL"
	studioRuleR2Marker = "STUDIO_RULE_PIN_R2_DRIFTED_SENTINEL"
)

type recordedModelReq struct {
	kind string
	body string
}

type studioRulesProvider struct {
	srv         *httptest.Server
	mu          sync.Mutex
	reqs        []recordedModelReq
	roleScripts map[string][]http.HandlerFunc
	roleNext    map[string]int
	ids         atomic.Int64
}

func newStudioRulesProvider(t *testing.T) *studioRulesProvider {
	t.Helper()
	p := &studioRulesProvider{
		roleScripts: map[string][]http.HandlerFunc{},
		roleNext:    map[string]int{},
	}
	p.srv = httptest.NewServer(http.HandlerFunc(p.serve))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *studioRulesProvider) on(role string, handlers ...http.HandlerFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.roleScripts[role] = append(p.roleScripts[role], handlers...)
}

func (p *studioRulesProvider) recorded() []recordedModelReq {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Clone(p.reqs)
}

func (p *studioRulesProvider) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.reqs)
}

func (p *studioRulesProvider) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	if r.URL.Path != "/v1/responses" {
		http.NotFound(w, r)
		return
	}
	var payload struct {
		Tools []struct {
			Name string `json:"name"`
		} `json:"tools"`
	}
	_ = json.Unmarshal(raw, &payload)
	toolSet := map[string]bool{}
	for _, tool := range payload.Tools {
		toolSet[tool.Name] = true
	}

	kind := "build"
	switch {
	case toolSet["submit_decision_check"]:
		kind = "aux_decision_check"
	case toolSet["submit_literal_check"]:
		kind = "aux_literal_check"
	case toolSet["submit_title_check"]:
		kind = "aux_title_check"
	case toolSet["submit_contract_review"]:
		kind = "aux_contract_review"
	case toolSet["submit_contract_confirmation"]:
		kind = "aux_contract_confirmation"
	case toolSet["submit_question_check"]:
		kind = "aux_question_check"
	case toolSet["submit_request_check"]:
		kind = "aux_request_check"
	case toolSet["submit_review"]:
		kind = "review"
	case toolSet["submit_refinement"]:
		kind = "refine"
	case toolSet["submit"]:
		kind = "shape"
	}

	p.mu.Lock()
	p.reqs = append(p.reqs, recordedModelReq{kind: kind, body: string(raw)})
	var h http.HandlerFunc
	if !strings.HasPrefix(kind, "aux_") {
		idx := p.roleNext[kind]
		if idx < len(p.roleScripts[kind]) {
			h = p.roleScripts[kind][idx]
		}
		p.roleNext[kind] = idx + 1
	}
	p.mu.Unlock()

	switch kind {
	case "aux_decision_check":
		p.writeSSECalls(w, "submit_decision_check", map[string]any{"items": []any{}})
		return
	case "aux_literal_check":
		p.writeSSECalls(w, "submit_literal_check", map[string]any{"items": []any{}})
		return
	case "aux_title_check":
		p.writeSSECalls(w, "submit_title_check", map[string]any{"imperative": true, "why": "starts with an imperative verb"})
		return
	case "aux_contract_review":
		p.writeSSECalls(w, "submit_contract_review", map[string]any{"findings": []any{}, "environment": []any{}, "properties": []any{}})
		return
	case "aux_contract_confirmation":
		p.writeSSECalls(w, "submit_contract_confirmation", map[string]any{"verdicts": []any{}})
		return
	case "aux_question_check":
		p.writeSSECalls(w, "submit_question_check", map[string]any{"items": []any{map[string]any{"number": 1, "class": "ui_ux", "why": "user choice"}}})
		return
	case "aux_request_check":
		p.writeSSECalls(w, "submit_request_check", map[string]any{"request_contradictions": []any{}})
		return
	}

	if h == nil {
		var bodyObj struct {
			Input []struct {
				Type   string `json:"type"`
				Output string `json:"output"`
			} `json:"input"`
		}
		_ = json.Unmarshal(raw, &bodyObj)
		lastOut := ""
		for _, item := range bodyObj.Input {
			if item.Type == "function_call_output" {
				lastOut = item.Output
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		msg, _ := json.Marshal(map[string]any{"error": map[string]any{"code": "invalid_request_error", "message": "no scripted handler for " + kind + "; last tool output: " + lastOut}})
		_, _ = w.Write(msg)
		return
	}
	h(w, r)
}

func (p *studioRulesProvider) writeSSECalls(w http.ResponseWriter, pairs ...any) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Request-Id", fmt.Sprintf("req-%d", p.ids.Add(1)))
	writeEvent := func(v any) {
		b, _ := json.Marshal(v)
		_, _ = io.WriteString(w, "data: "+string(b)+"\n\n")
	}
	for i := 0; i < len(pairs); i += 2 {
		name := pairs[i].(string)
		args, _ := json.Marshal(pairs[i+1])
		id := p.ids.Add(1)
		writeEvent(map[string]any{
			"type":         "response.output_item.done",
			"output_index": i / 2,
			"item": map[string]any{
				"type":      "function_call",
				"id":        fmt.Sprintf("fc-%d", id),
				"call_id":   fmt.Sprintf("call-%d", id),
				"name":      name,
				"arguments": string(args),
			},
		})
	}
	writeEvent(map[string]any{
		"type": "response.completed",
		"response": map[string]any{
			"status": "completed",
			"usage": map[string]any{
				"input_tokens":          10,
				"output_tokens":         5,
				"input_tokens_details":  map[string]any{"cached_tokens": 0},
				"output_tokens_details": map[string]any{"reasoning_tokens": 0},
			},
		},
	})
}

func (p *studioRulesProvider) calls(pairs ...any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		p.writeSSECalls(w, pairs...)
	}
}

func retryAfter503Handler(seconds string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", seconds)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"error":{"code":"server_error","message":"temporarily unavailable"}}`)
	}
}

type studioRulesEnv struct {
	t         *testing.T
	bin       string
	root      string
	home      string
	aux       string
	baseEnv   []string
	staleSrv  *httptest.Server
	staleHits *atomic.Int64
}

func newStudioRulesEnv(t *testing.T, slug, providerURL string) *studioRulesEnv {
	t.Helper()
	built := sharedCLI(t)
	prefix, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(prefix, "lib", "kogen", "bin", "kogen")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutable(built, bin); err != nil {
		t.Fatal(err)
	}
	install := filepath.Dir(filepath.Dir(bin))
	node := filepath.Join(install, "node")
	if err := os.WriteFile(node, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "node-path"), []byte(node+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(install, "lib", "cucumber", "node_modules", "@cucumber", "cucumber"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(install, "lib", "VERSION"), []byte("kogen v0.1.0-dev.studiorules (2026-12-29)\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	aux, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	hooks, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	var staleHits atomic.Int64
	staleSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		staleHits.Add(1)
		http.Error(w, "stale studio-rules.yaml forbidden", http.StatusForbidden)
	}))
	t.Cleanup(staleSrv.Close)

	var baseEnv []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(key, "KOGEN_") || strings.HasPrefix(key, "GIT_") || key == "HOME" {
			continue
		}
		baseEnv = append(baseEnv, kv)
	}
	baseEnv = append(baseEnv,
		"HOME="+home,
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_TERMINAL_PROMPT=0",
		"KOGEN_PROVIDER_URL="+providerURL,
		"KOGEN_AUTH_URL="+providerURL,
	)

	credsDir := filepath.Join(home, ".kogen", "credentials")
	if err := os.MkdirAll(credsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	creds := fmt.Sprintf(`{"client_id":"oaiapp_sr","access_token":"fake-access","refresh_token":"fake-refresh","expires_at":%d}`, time.Now().Unix()+3600)
	if err := os.WriteFile(filepath.Join(credsDir, "chatgpt.json"), []byte(creds), 0o600); err != nil {
		t.Fatal(err)
	}

	e := &studioRulesEnv{
		t:         t,
		bin:       bin,
		root:      root,
		home:      home,
		aux:       aux,
		baseEnv:   baseEnv,
		staleSrv:  staleSrv,
		staleHits: &staleHits,
	}

	feature := studioRulesFeature(slug)
	writeStudioFile(t, filepath.Join(aux, "red.ndjson"), studioRulesCucumberReport(t, slug, feature, "FAILED"), 0o644)
	writeStudioFile(t, filepath.Join(aux, "green.ndjson"), studioRulesCucumberReport(t, slug, feature, "PASSED"), 0o644)
	acceptScript := filepath.Join(aux, "accept.sh")
	writeStudioFile(t, acceptScript, fmt.Sprintf(`#!/bin/sh
case "$KOGEN_ACCEPTANCE_FEATURES" in */check.feature) : > "$KOGEN_ACCEPTANCE_REPORT"; exit 0;; esac
if grep -qx candidate app.txt; then
  cp '%[1]s/green.ndjson' "$KOGEN_ACCEPTANCE_REPORT"
  exit 0
fi
cp '%[1]s/red.ndjson' "$KOGEN_ACCEPTANCE_REPORT"
exit 1
`, aux), 0o755)

	e.git("init", "-q", "--initial-branch=main")
	e.git("config", "user.name", "Kogen Rules Test")
	e.git("config", "user.email", "rules-test@example.invalid")
	e.git("config", "commit.gpgsign", "false")
	e.git("config", "core.hooksPath", hooks)

	writeStudioFile(t, filepath.Join(root, ".gitignore"), "/.kogen/local/\n", 0o644)
	writeStudioFile(t, filepath.Join(root, "README.md"), "# Rules fixture\n", 0o644)
	writeStudioFile(t, filepath.Join(root, "app.txt"), "baseline\n", 0o644)
	writeStudioFile(t, filepath.Join(root, ".kogen/project.yaml"), fmt.Sprintf("version: 1\ncommands:\n  acceptance: {run: '%s', steps_dir: features/steps}\n", acceptScript), 0o644)
	writeStudioFile(t, filepath.Join(root, ".kogen/studio-rules.yaml"), fmt.Sprintf("server: %s\nworkspace: workspace\nproduct: product\nrepo: kogen\n", staleSrv.URL), 0o644)
	e.git("add", "-A")
	e.git("commit", "-qm", "baseline")
	return e
}

func writeStudioFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func (e *studioRulesEnv) git(args ...string) string {
	e.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = e.root
	cmd.Env = e.baseEnv
	out, err := cmd.CombinedOutput()
	if err != nil {
		e.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func (e *studioRulesEnv) runCLI(jobPath, tokenPath string, args ...string) (int, string, string) {
	e.t.Helper()
	cmd := exec.Command(e.bin, append(args, "--project", e.root)...)
	cmd.Dir = e.root
	env := slices.Clone(e.baseEnv)
	if jobPath != "" {
		env = append(env, "KOGEN_KNOWLEDGE_JOB="+jobPath)
	}
	if tokenPath != "" {
		env = append(env, "KOGEN_STUDIO_TOKEN_FILE="+tokenPath)
	}
	cmd.Env = env
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		e.t.Fatalf("kogen %v: %v\nstdout:\n%s\nstderr:\n%s", args, err, stdout.String(), stderr.String())
	}
	return code, stdout.String(), stderr.String()
}

func (e *studioRulesEnv) trackedSnapshot(slug string) (map[string]string, string) {
	e.t.Helper()
	files := map[string]string{}
	out := strings.TrimSpace(e.git("ls-files"))
	if out != "" {
		for _, rel := range strings.Split(out, "\n") {
			b, err := os.ReadFile(filepath.Join(e.root, rel))
			if err != nil {
				e.t.Fatalf("read tracked %s: %v", rel, err)
			}
			sum := sha256.Sum256(b)
			files[rel] = hex.EncodeToString(sum[:])
		}
	}
	approvalBytes, err := os.ReadFile(project.ApprovalPath(e.root, slug))
	approvalHash := ""
	if err == nil {
		sum := sha256.Sum256(approvalBytes)
		approvalHash = hex.EncodeToString(sum[:])
	}
	return files, approvalHash
}

func studioRulesFeature(slug string) string {
	return fmt.Sprintf("Feature: Update app marker\n  Scenario: Candidate updates app.txt\n    Then %s: app.txt holds candidate\n", slug)
}

func studioRulesIntent(slug, title, source string) string {
	return fmt.Sprintf(`# %s

Slug: %s
Model: not applicable — single file update without state machine

Acceptance:
- .kogen/intents/%s/acceptance.feature
- features/steps/%s__steps.js

Update app.txt to hold candidate.

## Decisions
- Use the selected layout option and update app.txt. (evidence: README.md) (source: %s)

## Tests
- none: covered by acceptance scenario

## Source comparison
- addressed: update app.txt; source %s; contract acceptance.feature.

## Feasibility
- none
`, title, slug, slug, slug, source, source)
}

func studioRulesSteps(slug string) string {
	return fmt.Sprintf("const { Then } = require('@cucumber/cucumber');\nThen('%s: app.txt holds candidate', function () {});\n", slug)
}

func studioRulesFiles(slug, title, source string) []map[string]any {
	return []map[string]any{
		{"path": fmt.Sprintf(".kogen/intents/%s/intent.md", slug), "content": studioRulesIntent(slug, title, source)},
		{"path": fmt.Sprintf(".kogen/intents/%s/acceptance.feature", slug), "content": studioRulesFeature(slug)},
		{"path": fmt.Sprintf("features/steps/%s__steps.js", slug), "content": studioRulesSteps(slug)},
	}
}

func studioRulesCucumberReport(t *testing.T, slug, feature, status string) string {
	t.Helper()
	scenarios, err := project.ParseGherkin(feature)
	if err != nil {
		t.Fatal(err)
	}
	uri := project.FeaturePath(slug)
	sc := scenarios[0]
	var astSteps, pickleSteps, testSteps, finished []any
	for j, st := range sc.Steps {
		astSteps = append(astSteps, map[string]any{"id": fmt.Sprintf("as-%d", j+1), "location": map[string]any{"line": st.Line}, "keyword": st.Keyword})
		pickleSteps = append(pickleSteps, map[string]any{"id": fmt.Sprintf("ps-%d", j+1), "astNodeIds": []any{fmt.Sprintf("as-%d", j+1)}, "text": st.Text})
		testSteps = append(testSteps, map[string]any{"id": fmt.Sprintf("ts-%d", j+1), "pickleStepId": fmt.Sprintf("ps-%d", j+1)})
		finished = append(finished, map[string]any{"testStepFinished": map[string]any{"testCaseStartedId": "s-1", "testStepId": fmt.Sprintf("ts-%d", j+1), "testStepResult": map[string]any{"status": status}}})
	}
	events := []any{
		map[string]any{"gherkinDocument": map[string]any{"uri": uri, "feature": map[string]any{"children": []any{
			map[string]any{"scenario": map[string]any{"id": "sc-1", "location": map[string]any{"line": sc.Line}, "steps": astSteps, "examples": []any{}}},
		}}}},
		map[string]any{"pickle": map[string]any{"id": "pk-1", "uri": uri, "name": sc.Name, "astNodeIds": []any{"sc-1"}, "steps": pickleSteps}},
		map[string]any{"testCase": map[string]any{"id": "tc-1", "pickleId": "pk-1", "testSteps": testSteps}},
		map[string]any{"testCaseStarted": map[string]any{"id": "s-1", "testCaseId": "tc-1"}},
	}
	events = append(events, finished...)
	events = append(events, map[string]any{"testCaseFinished": map[string]any{"testCaseStartedId": "s-1", "willBeRetried": false}})
	var b strings.Builder
	for _, ev := range events {
		raw, err := json.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(raw)
		b.WriteByte('\n')
	}
	return b.String()
}

func extractApproveHash(t *testing.T, out string) string {
	t.Helper()
	re := regexp.MustCompile(`kogen intent approve [a-z0-9-]+ ([0-9a-f]{64})`)
	m := re.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("got approve card without hash:\n%s", out)
	}
	return m[1]
}

func extractBuildID(t *testing.T, out string) string {
	t.Helper()
	re := regexp.MustCompile(`\(Build ([0-9a-f]{8})\)`)
	m := re.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("got build output without build id:\n%s", out)
	}
	return m[1]
}

func assertNoStudioRulesDir(t *testing.T, root string) {
	t.Helper()
	p := filepath.Join(root, ".kogen/local/studio-rules")
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatalf("path %s: got lstat err=%v, want os.ErrNotExist", p, err)
	}
}

func assertFailClosedAtBoundary(t *testing.T, e *studioRulesEnv, prov *studioRulesProvider, jobSpec knowledgeJob, jobPath, tokenPath, slug, label string, args ...string) {
	t.Helper()
	origJob, err := os.ReadFile(jobPath)
	if err != nil {
		t.Fatal(err)
	}
	origFiles, origApproval := e.trackedSnapshot(slug)

	checkRefused := func(caseName string) {
		t.Helper()
		beforeReqs := prov.count()
		code, out, errOut := e.runCLI(jobPath, tokenPath, args...)
		if code != 3 {
			t.Fatalf("%s (%s): got exit %d, want 3\nstdout:\n%s\nstderr:\n%s", label, caseName, code, out, errOut)
		}
		if got := prov.count(); got != beforeReqs {
			t.Fatalf("%s (%s): got %d model calls, want 0 new calls (before=%d)", label, caseName, got-beforeReqs, beforeReqs)
		}
		gotFiles, gotApproval := e.trackedSnapshot(slug)
		if !equalStringMaps(gotFiles, origFiles) {
			t.Fatalf("%s (%s): tracked files changed", label, caseName)
		}
		if gotApproval != origApproval {
			t.Fatalf("%s (%s): approval changed: got %q, want %q", label, caseName, gotApproval, origApproval)
		}
	}

	swapped := jobSpec
	swapped.Repo = "other-repo"
	swappedRaw, err := json.Marshal(swapped)
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(swappedRaw))
	checkRefused("changed repo")
	writeKnowledgeFixture(t, jobPath, string(origJob))

	for _, name := range []string{"shape.md", "build.md", "review.md", "manifest.json"} {
		target := filepath.Join(e.root, ".kogen/local/knowledge", name)
		orig, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("%s read %s: %v", label, name, err)
		}
		if err := os.Chmod(target, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, append(append([]byte(nil), orig...), '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		checkRefused("altered " + name)
		if err := os.Remove(target); err != nil {
			t.Fatal(err)
		}
		checkRefused("deleted " + name)
		if err := os.WriteFile(target, orig, 0o400); err != nil {
			t.Fatal(err)
		}
	}
}

func equalStringMaps(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func assertRoleDeliveries(t *testing.T, reqs []recordedModelReq, wantRole string, wantMarker, forbidMarker string) {
	t.Helper()
	roleCount := 0
	for i, req := range reqs {
		if strings.Contains(req.body, forbidMarker) {
			t.Fatalf("request %d (%s) unexpectedly contained %q", i, req.kind, forbidMarker)
		}
		if req.kind == wantRole {
			roleCount++
			if got := strings.Count(req.body, wantMarker); got != 1 {
				t.Fatalf("request %d (%s): got %d occurrences of %q, want 1", i, req.kind, got, wantMarker)
			}
		}
	}
	if roleCount == 0 {
		t.Fatalf("got 0 requests for role %q, want at least 1", wantRole)
	}
}

func assertNoRequestContains(t *testing.T, reqs []recordedModelReq, forbidMarker string) {
	t.Helper()
	for i, req := range reqs {
		if strings.Contains(req.body, forbidMarker) {
			t.Fatalf("request %d (%s) unexpectedly contained %q", i, req.kind, forbidMarker)
		}
	}
}

func TestKnowledgeStudioRules(t *testing.T) {
	t.Parallel()
	const token = "synthetic-studio-token"
	r1 := []studioRuleFixture{{
		ID:        "studio-rule-pin",
		Revision:  1,
		Scope:     "repo",
		Topic:     "pinning",
		Text:      studioRuleR1Marker,
		Owner:     "Studio",
		Overrides: []any{},
	}}
	r2 := []studioRuleFixture{{
		ID:        "studio-rule-pin",
		Revision:  2,
		Scope:     "repo",
		Topic:     "pinning",
		Text:      studioRuleR2Marker,
		Owner:     "Studio",
		Overrides: []any{},
	}}

	t.Run("model_shape_six_boundaries_and_fail_closed", func(t *testing.T) {
		t.Parallel()
		const slug = "rules-model"
		prov := newStudioRulesProvider(t)
		studioSrv, rulesPtr, _, ruleReqs := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", r1)
		e := newStudioRulesEnv(t, slug, prov.srv.URL)

		tokenPath := filepath.Join(e.aux, "token")
		writeKnowledgeFixture(t, tokenPath, token+"\n")
		jobPath := filepath.Join(e.aux, "job.json")
		jobSpec := knowledgeJob{
			Root:      e.root,
			Slug:      slug,
			ID:        "model-attempt-1",
			Workspace: "workspace",
			Product:   "product",
			Repo:      "kogen",
			Server:    studioSrv.URL,
		}
		rawJob, err := json.Marshal(jobSpec)
		if err != nil {
			t.Fatal(err)
		}
		writeKnowledgeFixture(t, jobPath, string(rawJob))

		reqFile := filepath.Join(e.aux, "request.md")
		writeStudioFile(t, reqFile, "Update app.txt with the candidate marker.\n", 0o644)
		ansFile := filepath.Join(e.aux, "answers.txt")
		writeStudioFile(t, ansFile, "1: a\n", 0o644)
		revFile := filepath.Join(e.aux, "correction.md")
		writeStudioFile(t, revFile, "Clarify the Intent title.\n", 0o644)

		prov.on("shape", prov.calls("submit", map[string]any{
			"questions": []any{map[string]any{
				"question": "Which layout?",
				"options":  []any{map[string]any{"label": "grid"}, map[string]any{"label": "list"}},
			}},
		}))

		code, out, errOut := e.runCLI(jobPath, tokenPath, "intent", "shape", slug, reqFile)
		if code != 5 {
			t.Fatalf("initial shape: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after initial shape studio_workflow rules calls: got %d, want 1", got)
		}
		initialReqs := prov.recorded()
		assertRoleDeliveries(t, initialReqs, "shape", studioRuleR1Marker, studioRuleR2Marker)

		r2Copy := append([]studioRuleFixture(nil), r2...)
		rulesPtr.Store(&r2Copy)

		assertFailClosedAtBoundary(t, e, prov, jobSpec, jobPath, tokenPath, slug, "pending answers", "intent", "shape", slug, ansFile)

		afterInitial := prov.count()
		initialIntentFiles := studioRulesFiles(slug, "Update app marker", "answer 1")
		prov.on("shape",
			prov.calls("read_file", map[string]any{"path": "README.md"}),
			prov.calls("submit", map[string]any{"files": initialIntentFiles}),
			prov.calls("submit", map[string]any{"files": initialIntentFiles[:1]}),
		)
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "shape", slug, ansFile)
		if code != 0 {
			t.Fatalf("pending answers shape: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after pending answers studio_workflow rules calls: got %d, want 1", got)
		}
		assertRoleDeliveries(t, prov.recorded()[afterInitial:], "shape", studioRuleR1Marker, studioRuleR2Marker)

		code, cardOut, errOut := e.runCLI(jobPath, tokenPath, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve card: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, cardOut, errOut)
		}
		cardHash := extractApproveHash(t, cardOut)

		assertFailClosedAtBoundary(t, e, prov, jobSpec, jobPath, tokenPath, slug, "refine", "intent", "shape", slug, "--revise", cardHash, revFile)

		afterPending := prov.count()
		refinedFiles := studioRulesFiles(slug, "Clarified app marker", "answer 1")
		prov.on("refine",
			prov.calls("read_file", map[string]any{"path": "README.md"}),
			prov.calls("submit_refinement", map[string]any{"files": refinedFiles[:1]}),
			prov.calls("submit_refinement", map[string]any{"files": refinedFiles[:1]}),
		)
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "shape", slug, "--revise", cardHash, revFile)
		if code != 0 {
			t.Fatalf("refine: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after refine studio_workflow rules calls: got %d, want 1", got)
		}
		assertRoleDeliveries(t, prov.recorded()[afterPending:], "refine", studioRuleR1Marker, studioRuleR2Marker)

		beforeApprove := prov.count()
		code, cardOut, errOut = e.runCLI(jobPath, tokenPath, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("post-refine approve card: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, cardOut, errOut)
		}
		refinedHash := extractApproveHash(t, cardOut)
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "approve", slug, refinedHash)
		if code != 0 {
			t.Fatalf("approve: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := prov.count(); got != beforeApprove {
			t.Fatalf("approve model calls: got %d, want 0", got-beforeApprove)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after approve studio_workflow rules calls: got %d, want 1", got)
		}

		assertFailClosedAtBoundary(t, e, prov, jobSpec, jobPath, tokenPath, slug, "build", "intent", "build", slug)

		afterApprove := prov.count()
		prov.on("build",
			prov.calls("write_file", map[string]any{"path": "app.txt", "content": "candidate\n"}),
			prov.calls("finish", map[string]any{"summary": "Updated app.txt to candidate."}),
		)
		prov.on("review", retryAfter503Handler("61"))

		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "build", slug)
		if code != 4 {
			t.Fatalf("first build interrupted at review: got exit %d, want 4\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		buildID := extractBuildID(t, out+errOut)
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after first build studio_workflow rules calls: got %d, want 1", got)
		}
		firstBuildReqs := prov.recorded()[afterApprove:]
		assertRoleDeliveries(t, firstBuildReqs, "build", studioRuleR1Marker, studioRuleR2Marker)
		assertRoleDeliveries(t, firstBuildReqs, "review", studioRuleR1Marker, studioRuleR2Marker)

		assertFailClosedAtBoundary(t, e, prov, jobSpec, jobPath, tokenPath, slug, "resume", "intent", "resume", buildID)

		afterFirstBuild := prov.count()
		prov.on("review", prov.calls("submit_review", map[string]any{"verdict": "approve", "findings": []any{}}))
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "resume", buildID)
		if code != 0 {
			t.Fatalf("resume: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after resume studio_workflow rules calls: got %d, want 1", got)
		}
		assertRoleDeliveries(t, prov.recorded()[afterFirstBuild:], "review", studioRuleR1Marker, studioRuleR2Marker)
		assertNoRequestContains(t, prov.recorded(), studioRuleR2Marker)
		if got := e.staleHits.Load(); got != 0 {
			t.Fatalf("stale studio-rules.yaml hits: got %d, want 0", got)
		}
		assertNoStudioRulesDir(t, e.root)
	})

	t.Run("prose_request_as_intent", func(t *testing.T) {
		t.Parallel()
		const slug = "rules-prose"
		prov := newStudioRulesProvider(t)
		studioSrv, rulesPtr, _, ruleReqs := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", r1)
		e := newStudioRulesEnv(t, slug, prov.srv.URL)

		tokenPath := filepath.Join(e.aux, "token")
		writeKnowledgeFixture(t, tokenPath, token+"\n")
		jobPath := filepath.Join(e.aux, "job.json")
		jobSpec := knowledgeJob{
			Root:      e.root,
			Slug:      slug,
			ID:        "prose-attempt-1",
			Workspace: "workspace",
			Product:   "product",
			Repo:      "kogen",
			Server:    studioSrv.URL,
		}
		rawJob, err := json.Marshal(jobSpec)
		if err != nil {
			t.Fatal(err)
		}
		writeKnowledgeFixture(t, jobPath, string(rawJob))

		proseReq := filepath.Join(e.aux, "prose-request.md")
		writeStudioFile(t, proseReq, `# Update app text

## Problem

app.txt currently holds baseline instead of candidate.

## Need

Update app.txt so that it holds candidate.

## Acceptance

- app.txt contains the single line candidate after build completes
`, 0o644)
		corrFile := filepath.Join(e.aux, "correction.md")
		writeStudioFile(t, corrFile, "Keep the trailing newline in app.txt.\n", 0o644)

		code, out, errOut := e.runCLI(jobPath, tokenPath, "intent", "shape", slug, proseReq)
		if code != 0 {
			t.Fatalf("prose shape: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := prov.count(); got != 0 {
			t.Fatalf("prose shape model calls: got %d, want 0", got)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after prose shape studio_workflow rules calls: got %d, want 1", got)
		}

		r2Copy := append([]studioRuleFixture(nil), r2...)
		rulesPtr.Store(&r2Copy)

		code, cardOut, errOut := e.runCLI(jobPath, tokenPath, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("prose approve card: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, cardOut, errOut)
		}
		cardHash := extractApproveHash(t, cardOut)

		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "shape", slug, "--revise", cardHash, corrFile)
		if code != 0 {
			t.Fatalf("prose revise: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := prov.count(); got != 0 {
			t.Fatalf("prose revise model calls: got %d, want 0", got)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after prose revise studio_workflow rules calls: got %d, want 1", got)
		}

		code, cardOut, errOut = e.runCLI(jobPath, tokenPath, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("prose post-revise card: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, cardOut, errOut)
		}
		revisedHash := extractApproveHash(t, cardOut)
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "approve", slug, revisedHash)
		if code != 0 {
			t.Fatalf("prose approve: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}

		prov.on("build",
			func(w http.ResponseWriter, r *http.Request) {
				writes := []any{"write_file", map[string]any{"path": "app.txt", "content": "candidate\n"}}
				reqs := prov.recorded()
				if strings.Contains(reqs[len(reqs)-1].body, "# Scenarios and model to write") {
					writes = append(writes, "write_file", map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": studioRulesFeature(slug) + "# model: none — single file update without state machine\n"},
						"write_file", map[string]any{"path": "spec/" + slug + ".feature", "content": studioRulesFeature(slug)})
				}
				prov.calls(writes...)(w, r)
			},
			prov.calls("finish", map[string]any{"summary": "Updated app.txt to candidate."}),
		)
		prov.on("review", prov.calls("submit_review", map[string]any{"verdict": "approve", "findings": []any{}}))

		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "build", slug)
		if code != 0 {
			t.Fatalf("prose build: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after prose build studio_workflow rules calls: got %d, want 1", got)
		}
		reqs := prov.recorded()
		assertRoleDeliveries(t, reqs, "build", studioRuleR1Marker, studioRuleR2Marker)
		assertRoleDeliveries(t, reqs, "review", studioRuleR1Marker, studioRuleR2Marker)
		assertNoRequestContains(t, reqs, studioRuleR2Marker)
		if got := e.staleHits.Load(); got != 0 {
			t.Fatalf("stale studio-rules.yaml hits: got %d, want 0", got)
		}
		assertNoStudioRulesDir(t, e.root)
	})

	t.Run("fresh_attempt_fetches_r2", func(t *testing.T) {
		t.Parallel()
		const slug = "rules-fresh"
		prov := newStudioRulesProvider(t)
		studioSrv, _, _, ruleReqs := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", r2)
		e := newStudioRulesEnv(t, slug, prov.srv.URL)

		tokenPath := filepath.Join(e.aux, "token")
		writeKnowledgeFixture(t, tokenPath, token+"\n")
		jobPath := filepath.Join(e.aux, "job.json")
		jobSpec := knowledgeJob{
			Root:      e.root,
			Slug:      slug,
			ID:        "fresh-attempt-2",
			Workspace: "workspace",
			Product:   "product",
			Repo:      "kogen",
			Server:    studioSrv.URL,
		}
		rawJob, err := json.Marshal(jobSpec)
		if err != nil {
			t.Fatal(err)
		}
		writeKnowledgeFixture(t, jobPath, string(rawJob))

		reqFile := filepath.Join(e.aux, "request.md")
		writeStudioFile(t, reqFile, "Update app.txt with the candidate marker.\n", 0o644)

		freshFiles := studioRulesFiles(slug, "Fresh app marker", "request")
		prov.on("shape",
			prov.calls("read_file", map[string]any{"path": "README.md"}),
			prov.calls("submit", map[string]any{"files": freshFiles}),
			prov.calls("submit", map[string]any{"files": freshFiles[:1]}),
		)
		code, out, errOut := e.runCLI(jobPath, tokenPath, "intent", "shape", slug, reqFile)
		if code != 0 {
			t.Fatalf("fresh shape: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after fresh shape studio_workflow rules calls: got %d, want 1", got)
		}

		code, cardOut, errOut := e.runCLI(jobPath, tokenPath, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("fresh approve card: got exit %d, want 5\nstdout:\n%s\nstderr:\n%s", code, cardOut, errOut)
		}
		hash := extractApproveHash(t, cardOut)
		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "approve", slug, hash)
		if code != 0 {
			t.Fatalf("fresh approve: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}

		prov.on("build",
			prov.calls("write_file", map[string]any{"path": "app.txt", "content": "candidate\n"}),
			prov.calls("finish", map[string]any{"summary": "Updated app.txt to candidate."}),
		)
		prov.on("review", prov.calls("submit_review", map[string]any{"verdict": "approve", "findings": []any{}}))

		code, out, errOut = e.runCLI(jobPath, tokenPath, "intent", "build", slug)
		if code != 0 {
			t.Fatalf("fresh build: got exit %d, want 0\nstdout:\n%s\nstderr:\n%s", code, out, errOut)
		}
		if got := ruleReqs.Load(); got != 1 {
			t.Fatalf("after fresh build studio_workflow rules calls: got %d, want 1", got)
		}
		reqs := prov.recorded()
		assertRoleDeliveries(t, reqs, "shape", studioRuleR2Marker, studioRuleR1Marker)
		assertRoleDeliveries(t, reqs, "build", studioRuleR2Marker, studioRuleR1Marker)
		assertRoleDeliveries(t, reqs, "review", studioRuleR2Marker, studioRuleR1Marker)
		assertNoRequestContains(t, reqs, studioRuleR1Marker)
		if got := e.staleHits.Load(); got != 0 {
			t.Fatalf("stale studio-rules.yaml hits: got %d, want 0", got)
		}
		assertNoStudioRulesDir(t, e.root)
	})
}
