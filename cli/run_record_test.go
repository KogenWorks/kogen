package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	runRecSlug        = "demo-feature"
	runRecVersion     = "kogen v0.1.0-dev.runrectest (2026-12-22)"
	runRecNoTelemetry = "Kogen sends nothing anywhere: the record stays in the checkout and a collector reads the file."
	runRecFeature     = "Feature: Demo feature\n  Scenario: Candidate passes\n    Then the demo candidate passes\n"
)

var runRecStandardEvents = map[string]bool{
	"run_start":  true,
	"run_end":    true,
	"model_turn": true,
	"tool_use":   true,
	"check_run":  true,
	"round":      true,
	"wait":       true,
	"allowance":  true,
}

type runRecProvider struct {
	srv    *httptest.Server
	mu     sync.Mutex
	script []http.HandlerFunc
	next   int
	ids    atomic.Int64
}

func newRunRecProvider(t *testing.T, handlers ...http.HandlerFunc) *runRecProvider {
	t.Helper()
	p := &runRecProvider{script: handlers}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		if r.URL.Path != "/v1/responses" {
			http.NotFound(w, r)
			return
		}
		p.mu.Lock()
		var h http.HandlerFunc
		if p.next < len(p.script) {
			h = p.script[p.next]
		}
		p.next++
		p.mu.Unlock()
		if h == nil {
			http.Error(w, `{"error":{"message":"script exhausted"}}`, http.StatusBadRequest)
			return
		}
		h(w, r)
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *runRecProvider) toolCall(name string, args any) http.HandlerFunc {
	b, _ := json.Marshal(args)
	id := p.ids.Add(1)
	item := map[string]any{
		"type":      "function_call",
		"id":        fmt.Sprintf("fc-%d", id),
		"call_id":   fmt.Sprintf("call-%d", id),
		"name":      name,
		"arguments": string(b),
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Request-Id", fmt.Sprintf("req-%d", id))
		writeSSE := func(v any) {
			raw, _ := json.Marshal(v)
			_, _ = io.WriteString(w, "data: "+string(raw)+"\n\n")
		}
		writeSSE(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": item})
		writeSSE(map[string]any{"type": "response.completed", "response": map[string]any{
			"id":     fmt.Sprintf("resp-%d", id),
			"status": "completed",
			"usage": map[string]any{
				"input_tokens":          10,
				"output_tokens":         5,
				"input_tokens_details":  map[string]any{"cached_tokens": 0},
				"output_tokens_details": map[string]any{"reasoning_tokens": 0},
			},
		}})
	}
}

type runRecProject struct {
	t    *testing.T
	bin  string
	root string
	aux  string
	env  []string
}

func runRecCucumberReport(t *testing.T, slug, status string) string {
	t.Helper()
	scenarios, err := project.ParseGherkin(runRecFeature)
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

func newRunRecProject(t *testing.T, slug string, withIntent bool, providerURL string) *runRecProject {
	t.Helper()
	built := sharedCLI(t)
	prefix := t.TempDir()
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
	if err := os.WriteFile(filepath.Join(install, "lib", "VERSION"), []byte(runRecVersion+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	home := t.TempDir()
	p := &runRecProject{t: t, bin: bin, root: t.TempDir(), aux: t.TempDir()}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "HOME=") &&
			!strings.HasPrefix(kv, "KOGEN_PROVIDER_URL=") && !strings.HasPrefix(kv, "KOGEN_AUTH_URL=") &&
			!strings.HasPrefix(kv, "KOGEN_SHAPE_REQUEST_INTENT=") {
			p.env = append(p.env, kv)
		}
	}
	p.env = append(p.env, "HOME="+home, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	if providerURL != "" {
		p.env = append(p.env, "KOGEN_PROVIDER_URL="+providerURL, "KOGEN_AUTH_URL="+providerURL)
	}
	credsDir := filepath.Join(home, ".kogen", "credentials")
	if err := os.MkdirAll(credsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	creds := fmt.Sprintf(`{"client_id":"oaiapp_rr","access_token":"fake-access","refresh_token":"fake-refresh","expires_at":%d}`, time.Now().Unix()+3600)
	if err := os.WriteFile(filepath.Join(credsDir, "chatgpt.json"), []byte(creds), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.aux, "green.ndjson"), []byte(runRecCucumberReport(t, slug, "PASSED")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(p.aux, "red.ndjson"), []byte(runRecCucumberReport(t, slug, "FAILED")), 0o644); err != nil {
		t.Fatal(err)
	}

	p.git("init", "-q")
	p.git("config", "user.name", "Fixture")
	p.git("config", "user.email", "fixture@example.invalid")
	p.git("config", "core.hooksPath", t.TempDir())
	p.git("config", "commit.gpgsign", "false")
	p.write(".gitignore", ".kogen/local/\n")
	p.write("README.md", "# Demo\n")
	p.write("app.txt", "before\n")
	p.write(".kogen/project.yaml", "version: 1\ncommands:\n  acceptance:\n    run: 'sh ./accept.sh'\n    steps_dir: features/steps\n")
	p.write("accept.sh", fmt.Sprintf("#!/bin/sh\ncase \"$KOGEN_ACCEPTANCE_FEATURES\" in */check.feature) : > \"$KOGEN_ACCEPTANCE_REPORT\"; exit 0;; esac\nif [ \"$(cat app.txt)\" = \"candidate\" ]; then\n  cp '%s/green.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\n  exit 0\nfi\ncp '%s/red.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\nexit 1\n", p.aux, p.aux))
	if err := os.Chmod(filepath.Join(p.root, "accept.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if withIntent {
		intentMD := "# Demo feature\n\nSlug: " + slug + "\nModel: not applicable — fixture\nAcceptance:\n" +
			"- .kogen/intents/" + slug + "/acceptance.feature\n- features/steps/demo_steps.js\n\nDemo.\n\n" +
			"## Decisions\n- Demo decision. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n"
		p.write(project.IntentMDPath(slug), intentMD)
		p.write(project.FeaturePath(slug), runRecFeature)
		p.write("features/steps/demo_steps.js", "// steps\n")
	}
	p.git("add", "-A")
	p.git("commit", "-qm", "fixture project")
	return p
}

func (p *runRecProject) write(rel, content string) {
	p.t.Helper()
	full := filepath.Join(p.root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		p.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		p.t.Fatal(err)
	}
}

func (p *runRecProject) git(args ...string) {
	p.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = p.root
	cmd.Env = p.env
	if out, err := cmd.CombinedOutput(); err != nil {
		p.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (p *runRecProject) kogen(args ...string) (int, string, string) {
	p.t.Helper()
	cmd := exec.Command(p.bin, args...)
	cmd.Dir = p.root
	cmd.Env = p.env
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		p.t.Fatalf("kogen %v: %v\n%s", args, err, errb.String())
	}
	return code, out.String(), errb.String()
}

func (p *runRecProject) version() string {
	p.t.Helper()
	code, out, errb := p.kogen("version")
	if code != 0 {
		p.t.Fatalf("kogen version exit %d: %s %s", code, out, errb)
	}
	return strings.TrimSpace(out)
}

func runRecReadJSON(t *testing.T, path string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return m
}

func runRecReadNDJSON(t *testing.T, path string) []map[string]any {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	var lines []map[string]any
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("decode NDJSON line in %s: %v", path, err)
		}
		lines = append(lines, m)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("scan %s: %v", path, err)
	}
	return lines
}

func runRecLandedBuild(t *testing.T, slug string) (string, map[string]any, []map[string]any) {
	t.Helper()
	prov := newRunRecProvider(t)
	prov.script = []http.HandlerFunc{
		prov.toolCall("write_file", map[string]any{"path": "app.txt", "content": "candidate\n"}),
		prov.toolCall("submit_review", map[string]any{"verdict": "approve", "findings": []any{}}),
	}
	proj := newRunRecProject(t, slug, true, prov.srv.URL)
	wantVersion := proj.version()
	code, card, errb := proj.kogen("intent", "approve", slug, "--project", proj.root)
	hash := regexp.MustCompile(`\b[0-9a-f]{64}\b`).FindString(card)
	if code != 5 || hash == "" {
		t.Fatalf("approve card exit %d hash %q\n%s\n%s", code, hash, card, errb)
	}
	code, out, errb := proj.kogen("intent", "approve", slug, hash, "--project", proj.root)
	if code != 0 {
		t.Fatalf("approve exit %d\n%s\n%s", code, out, errb)
	}
	code, out, errb = proj.kogen("intent", "build", slug, "--project", proj.root)
	if code != 0 {
		t.Fatalf("build exit %d\n%s\n%s", code, out, errb)
	}
	res := runRecReadJSON(t, filepath.Join(proj.root, ".kogen", "local", "results", slug, "build.json"))
	buildID, _ := res["build_id"].(string)
	if buildID == "" {
		t.Fatalf("build.json missing build_id: %v", res)
	}
	rec := runRecReadNDJSON(t, filepath.Join(proj.root, ".kogen", "local", "records", buildID+".ndjson"))
	return wantVersion, res, rec
}

func runRecShapeRun(t *testing.T, slug string) (*runRecProject, string, map[string]any, []map[string]any) {
	t.Helper()
	prov := newRunRecProvider(t)
	prov.script = []http.HandlerFunc{
		prov.toolCall("submit", map[string]any{"questions": []any{map[string]any{
			"question": "Which output format?",
			"options":  []any{map[string]any{"label": "plain"}, map[string]any{"label": "json"}},
		}}}),
		prov.toolCall("submit_question_check", map[string]any{"items": []any{map[string]any{
			"number": 1, "class": "ui_ux", "why": "material UX choice",
		}}}),
	}
	proj := newRunRecProject(t, slug, false, prov.srv.URL)
	wantVersion := proj.version()
	reqFile := filepath.Join(proj.aux, "request.md")
	if err := os.WriteFile(reqFile, []byte("Add demo output.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errb := proj.kogen("intent", "shape", slug, reqFile, "--project", proj.root)
	if code != 5 {
		t.Fatalf("shape exit %d, want 5\n%s\n%s", code, out, errb)
	}
	res := runRecReadJSON(t, filepath.Join(proj.root, ".kogen", "local", "results", slug, "shape.json"))
	runID, _ := res["run"].(string)
	if runID == "" {
		t.Fatalf("shape.json missing run field: %v", res)
	}
	rec := runRecReadNDJSON(t, filepath.Join(proj.root, ".kogen", "local", "records", runID+".ndjson"))
	return proj, wantVersion, res, rec
}

func TestRunRecordBuildLinksStageResultAndVersion(t *testing.T) {
	t.Parallel()
	wantVersion, res, rec := runRecLandedBuild(t, runRecSlug)
	buildID, _ := res["build_id"].(string)
	if got, _ := res["run"].(string); got != buildID {
		t.Fatalf("build.json run got %q, want %q", got, buildID)
	}
	if len(rec) == 0 || rec[0]["event"] != "run_start" {
		t.Fatalf("first event got %v, want run_start", rec)
	}
	if got, _ := rec[0]["kogen_version"].(string); got != wantVersion {
		t.Fatalf("run_start.kogen_version got %q, want %q", got, wantVersion)
	}
}

func TestRunRecordShapeLinksStageResult(t *testing.T) {
	t.Parallel()
	_, wantVersion, _, rec := runRecShapeRun(t, runRecSlug)
	if len(rec) == 0 || rec[0]["event"] != "run_start" {
		t.Fatalf("first event got %v, want run_start", rec)
	}
	if got, _ := rec[0]["command"].(string); got != "shape" {
		t.Fatalf("run_start.command got %q, want %q", got, "shape")
	}
	if got, _ := rec[0]["intent"].(string); got != runRecSlug {
		t.Fatalf("run_start.intent got %q, want %q", got, runRecSlug)
	}
	if got, _ := rec[0]["kogen_version"].(string); got != wantVersion {
		t.Fatalf("run_start.kogen_version got %q, want %q", got, wantVersion)
	}
}

func TestRunRecordRefusalOmitsRunAndIgnoresPreexisting(t *testing.T) {
	t.Parallel()
	proj := newRunRecProject(t, runRecSlug, true, "")
	recordsDir := filepath.Join(proj.root, ".kogen", "local", "records")
	if err := os.MkdirAll(recordsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	preexisting := `{"v":1,"run":"aaaaaaaa","seq":1,"at":"2026-12-20T00:00:00.000000Z","stage":"","event":"run_start","command":"build","intent":"` + runRecSlug + `"}` + "\n"
	if err := os.WriteFile(filepath.Join(recordsDir, "aaaaaaaa.ndjson"), []byte(preexisting), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, _ := proj.kogen("intent", "build", runRecSlug, "--project", proj.root)
	if code == 0 {
		t.Fatalf("unapproved build exit got 0, want nonzero")
	}
	res := runRecReadJSON(t, filepath.Join(proj.root, ".kogen", "local", "results", runRecSlug, "build.json"))
	if got, _ := res["outcome"].(string); got != "refused" {
		t.Fatalf("build.json outcome got %q, want %q", got, "refused")
	}
	if val, exists := res["run"]; exists {
		t.Fatalf("build.json run got %v, want omitted", val)
	}
}

func runRecClause(text, id string) string {
	marker := "**" + id + " — "
	start := strings.Index(text, marker)
	if start < 0 {
		return ""
	}
	rest := text[start:]
	next := regexp.MustCompile(`\n\*\*[A-Z]+-\d+a? — `).FindStringIndex(rest[len(marker):])
	if next != nil {
		return rest[:len(marker)+next[0]]
	}
	return rest
}

func TestRunRecordSpecDocumentsEmittedEventsAndProse(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "spec", "reference", "run-record.md"))
	if err != nil {
		t.Fatalf("read spec/reference/run-record.md: %v", err)
	}
	doc := string(raw)
	if !strings.Contains(doc, runRecNoTelemetry) {
		t.Fatalf("spec/reference/run-record.md missing owner no-telemetry sentence %q", runRecNoTelemetry)
	}

	_, _, buildRec := runRecLandedBuild(t, runRecSlug)
	_, _, _, shapeRec := runRecShapeRun(t, runRecSlug)

	tokens := map[string]bool{}
	collectNested := func(v any) {
		m, ok := v.(map[string]any)
		if !ok {
			return
		}
		for k := range m {
			tokens[k] = true
		}
	}
	for _, lines := range [][]map[string]any{buildRec, shapeRec} {
		for _, line := range lines {
			ev, _ := line["event"].(string)
			if !runRecStandardEvents[ev] {
				continue
			}
			tokens[ev] = true
			for k, v := range line {
				tokens[k] = true
				switch {
				case ev == "model_turn" && k == "usage":
					collectNested(v)
				case ev == "run_start" && k == "lineup":
					if lm, ok := v.(map[string]any); ok {
						for _, entry := range lm {
							collectNested(entry)
						}
					}
				case ev == "run_end" && (k == "usage" || k == "checks" || k == "waits"):
					if outer, ok := v.(map[string]any); ok {
						for _, entry := range outer {
							collectNested(entry)
						}
					}
				case ev == "run_end" && k == "tool_calls":
					if byRole, ok := v.(map[string]any); ok {
						for _, roleMap := range byRole {
							if rm, ok := roleMap.(map[string]any); ok {
								for _, entry := range rm {
									collectNested(entry)
								}
							}
						}
					}
				}
			}
		}
	}
	names := make([]string, 0, len(tokens))
	for name := range tokens {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if !strings.Contains(doc, name) {
			t.Fatalf("spec/reference/run-record.md missing standard event or field %q", name)
		}
	}

	bRaw, err := os.ReadFile(filepath.Join("..", "spec", "prose", "04-building.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(runRecClause(string(bRaw), "LOOP-10"), ".kogen/local/records") {
		t.Fatalf("LOOP-10 in spec/prose/04-building.md missing .kogen/local/records")
	}
	rRaw, err := os.ReadFile(filepath.Join("..", "spec", "prose", "06-reviewing.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(runRecClause(string(rRaw), "REV-7"), ".kogen/local/records") {
		t.Fatalf("REV-7 in spec/prose/06-reviewing.md missing .kogen/local/records")
	}
}
