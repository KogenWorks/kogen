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
	rrDefaultSlug = "demo-feature"
	rrVersionText = "kogen v0.1.0-dev.runrec (2026-12-21)"
	rrNoTelemetry = "Kogen sends nothing anywhere: the record stays in the checkout and a collector reads the file."
	rrFeature     = "Feature: Demo feature\n  Scenario: Candidate passes\n    Then the demo candidate passes\n"
)

func rrIntentMD(slug string) string {
	return "# Demo feature\n\nSlug: " + slug + "\nModel: not applicable — fixture\nAcceptance:\n" +
		"- .kogen/intents/" + slug + "/acceptance.feature\n- features/steps/demo_steps.js\n\nDemo.\n\n" +
		"## Decisions\n- Demo decision. (source: request)\n\n## Tests\n- none: fixture\n\n## Feasibility\n- none\n"
}

var rrStandardEvents = map[string]bool{
	"run_start":  true,
	"run_end":    true,
	"model_turn": true,
	"tool_use":   true,
	"check_run":  true,
	"round":      true,
	"wait":       true,
	"allowance":  true,
}

type rrHandler func(w http.ResponseWriter, r *http.Request)

type rrProvider struct {
	srv    *httptest.Server
	mu     sync.Mutex
	script []rrHandler
	next   int
	ids    atomic.Int64
}

func newRRProvider(t *testing.T, handlers ...rrHandler) *rrProvider {
	t.Helper()
	p := &rrProvider{script: handlers}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		if r.URL.Path != "/v1/responses" {
			http.NotFound(w, r)
			return
		}
		p.mu.Lock()
		var h rrHandler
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

func (p *rrProvider) call(name string, args any) rrHandler {
	b, _ := json.Marshal(args)
	id := p.ids.Add(1)
	item := map[string]any{
		"type":      "function_call",
		"id":        fmt.Sprintf("fc-%d", id),
		"call_id":   fmt.Sprintf("call-%d", id),
		"name":      name,
		"arguments": string(b),
	}
	return func(w http.ResponseWriter, r *http.Request) {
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

type rrEnv struct {
	t    *testing.T
	bin  string
	root string
	aux  string
	home string
	env  []string
}

func rrReport(t *testing.T, slug, status string) string {
	t.Helper()
	scenarios, err := project.ParseGherkin(rrFeature)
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

func newRREnv(t *testing.T, slug string, withIntent bool, providerURL string) *rrEnv {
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
	if err := os.WriteFile(filepath.Join(install, "lib", "VERSION"), []byte(rrVersionText+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	e := &rrEnv{t: t, bin: bin, root: t.TempDir(), aux: t.TempDir(), home: t.TempDir()}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "HOME=") &&
			!strings.HasPrefix(kv, "KOGEN_PROVIDER_URL=") && !strings.HasPrefix(kv, "KOGEN_AUTH_URL=") {
			e.env = append(e.env, kv)
		}
	}
	e.env = append(e.env, "HOME="+e.home, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0")
	if providerURL != "" {
		e.env = append(e.env, "KOGEN_PROVIDER_URL="+providerURL, "KOGEN_AUTH_URL="+providerURL)
	}
	credsDir := filepath.Join(e.home, ".kogen", "credentials")
	if err := os.MkdirAll(credsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	creds := fmt.Sprintf(`{"client_id":"oaiapp_rr","access_token":"fake-access","refresh_token":"fake-refresh","expires_at":%d}`, time.Now().Unix()+3600)
	if err := os.WriteFile(filepath.Join(credsDir, "chatgpt.json"), []byte(creds), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.aux, "green.ndjson"), []byte(rrReport(t, slug, "PASSED")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.aux, "red.ndjson"), []byte(rrReport(t, slug, "FAILED")), 0o644); err != nil {
		t.Fatal(err)
	}

	e.git("init", "-q")
	e.git("config", "user.name", "Fixture")
	e.git("config", "user.email", "fixture@example.invalid")
	e.git("config", "core.hooksPath", t.TempDir())
	e.git("config", "commit.gpgsign", "false")
	e.write(".gitignore", ".kogen/local/\n")
	e.write("README.md", "# Demo\n")
	e.write("app.txt", "before\n")
	e.write(".kogen/project.yaml", "version: 1\ncommands:\n  acceptance:\n    run: 'sh ./accept.sh'\n    steps_dir: features/steps\n")
	e.write("accept.sh", fmt.Sprintf("#!/bin/sh\ncase \"$KOGEN_ACCEPTANCE_FEATURES\" in */check.feature) : > \"$KOGEN_ACCEPTANCE_REPORT\"; exit 0;; esac\nif [ \"$(cat app.txt)\" = \"candidate\" ]; then\n  cp '%s/green.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\n  exit 0\nfi\ncp '%s/red.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\nexit 1\n", e.aux, e.aux))
	_ = os.Chmod(filepath.Join(e.root, "accept.sh"), 0o755)
	if withIntent {
		e.write(project.IntentMDPath(slug), rrIntentMD(slug))
		e.write(project.FeaturePath(slug), rrFeature)
		e.write("features/steps/demo_steps.js", "// steps\n")
	}
	e.git("add", "-A")
	e.git("commit", "-qm", "fixture project")
	return e
}

func (e *rrEnv) write(rel, content string) {
	e.t.Helper()
	full := filepath.Join(e.root, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

func (e *rrEnv) git(args ...string) {
	e.t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = e.root
	cmd.Env = e.env
	if out, err := cmd.CombinedOutput(); err != nil {
		e.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func (e *rrEnv) kogen(args ...string) (int, string, string) {
	e.t.Helper()
	cmd := exec.Command(e.bin, args...)
	cmd.Dir = e.root
	cmd.Env = e.env
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		e.t.Fatalf("kogen %v: %v\n%s", args, err, errb.String())
	}
	return code, out.String(), errb.String()
}

func (e *rrEnv) version() string {
	e.t.Helper()
	code, out, errb := e.kogen("version")
	if code != 0 {
		e.t.Fatalf("kogen version exit %d: %s %s", code, out, errb)
	}
	return strings.TrimSpace(out)
}

func rrReadJSON(t *testing.T, p string) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("run-record observation mismatch: missing file %s: %v", p, err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("run-record observation mismatch: invalid JSON in %s: %v", p, err)
	}
	return m
}

func rrReadNDJSON(t *testing.T, p string) []map[string]any {
	t.Helper()
	f, err := os.Open(p)
	if err != nil {
		t.Fatalf("run-record observation mismatch: missing record %s: %v", p, err)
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
			t.Fatalf("run-record observation mismatch: invalid NDJSON line in %s: %v", p, err)
		}
		lines = append(lines, m)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("run-record observation mismatch: read %s: %v", p, err)
	}
	return lines
}

func rrRunLandedBuild(t *testing.T, slug string) (*rrEnv, string, map[string]any, []map[string]any) {
	t.Helper()
	p := newRRProvider(t)
	p.script = []rrHandler{
		p.call("write_file", map[string]any{"path": "app.txt", "content": "candidate\n"}),
		p.call("submit_review", map[string]any{"verdict": "approve", "findings": []any{}}),
	}
	e := newRREnv(t, slug, true, p.srv.URL)
	wantVersion := e.version()
	code, card, errb := e.kogen("intent", "approve", slug, "--project", e.root)
	hash := regexp.MustCompile(`\b[0-9a-f]{64}\b`).FindString(card)
	if code != 5 || hash == "" {
		t.Fatalf("approve card exit %d hash %q\n%s\n%s", code, hash, card, errb)
	}
	code, out, errb := e.kogen("intent", "approve", slug, hash, "--project", e.root)
	if code != 0 {
		t.Fatalf("approve exit %d\n%s\n%s", code, out, errb)
	}
	code, out, errb = e.kogen("intent", "build", slug, "--project", e.root)
	if code != 0 {
		t.Fatalf("build exit %d\n%s\n%s", code, out, errb)
	}
	res := rrReadJSON(t, filepath.Join(e.root, ".kogen", "local", "results", slug, "build.json"))
	buildID, _ := res["build_id"].(string)
	if buildID == "" {
		t.Fatalf("run-record observation mismatch: build.json missing build_id: %v", res)
	}
	rec := rrReadNDJSON(t, filepath.Join(e.root, ".kogen", "local", "records", buildID+".ndjson"))
	return e, wantVersion, res, rec
}

func rrRunShape(t *testing.T, slug string) (*rrEnv, string, map[string]any, string, []map[string]any) {
	t.Helper()
	p := newRRProvider(t)
	p.script = []rrHandler{
		p.call("submit", map[string]any{"questions": []any{map[string]any{
			"question": "Which output format?",
			"options":  []any{map[string]any{"label": "plain"}, map[string]any{"label": "json"}},
		}}}),
		p.call("submit_question_check", map[string]any{"items": []any{map[string]any{
			"number": 1, "class": "ui_ux", "why": "material UX choice",
		}}}),
	}
	e := newRREnv(t, slug, false, p.srv.URL)
	wantVersion := e.version()
	reqFile := filepath.Join(e.aux, "request.md")
	if err := os.WriteFile(reqFile, []byte("Add demo output.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errb := e.kogen("intent", "shape", slug, reqFile, "--project", e.root)
	if code != 5 {
		t.Fatalf("shape exit %d, want 5\n%s\n%s", code, out, errb)
	}
	res := rrReadJSON(t, filepath.Join(e.root, ".kogen", "local", "results", slug, "shape.json"))
	dir := filepath.Join(e.root, ".kogen", "local", "records")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("run-record observation mismatch: missing records dir: %v", err)
	}
	var recName string
	for _, ent := range entries {
		if !ent.IsDir() && strings.HasSuffix(ent.Name(), ".ndjson") {
			recName = strings.TrimSuffix(ent.Name(), ".ndjson")
		}
	}
	if recName == "" {
		t.Fatalf("run-record observation mismatch: no shape record file written in %s", dir)
	}
	rec := rrReadNDJSON(t, filepath.Join(dir, recName+".ndjson"))
	return e, wantVersion, res, recName, rec
}

func rrCheckSpecDoc(doc string, records ...[]map[string]any) error {
	if !strings.Contains(doc, rrNoTelemetry) {
		return fmt.Errorf("spec/reference/run-record.md is missing required sentence %q", rrNoTelemetry)
	}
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
	for _, lines := range records {
		for _, line := range lines {
			ev, _ := line["event"].(string)
			if !rrStandardEvents[ev] {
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
			return fmt.Errorf("spec/reference/run-record.md is missing standard event or field %q", name)
		}
	}
	return nil
}

func rrClause(text, id string) string {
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

func TestAcceptanceRunRecord(t *testing.T) {
	var args []string
	for i, arg := range os.Args {
		if arg == "--" {
			args = os.Args[i+1:]
			break
		}
	}
	if len(args) == 0 {
		t.Fatal("missing mode argument")
	}
	mode := args[0]
	argOr := func(idx int, fallback string) string {
		if idx < len(args) && args[idx] != "" {
			return args[idx]
		}
		return fallback
	}

	switch mode {
	case "build-land":
		slug := argOr(1, rrDefaultSlug)
		_, wantVersion, res, rec := rrRunLandedBuild(t, slug)
		runID, ok := res["run"].(string)
		buildID, _ := res["build_id"].(string)
		if !ok || runID != buildID {
			t.Fatalf("run-record observation mismatch: build.json run = %v (present=%v), want build_id %q", res["run"], ok, buildID)
		}
		if len(rec) == 0 || rec[0]["event"] != "run_start" {
			t.Fatalf("run-record observation mismatch: record does not start with run_start: %v", rec)
		}
		if got, _ := rec[0]["kogen_version"].(string); got != wantVersion {
			t.Fatalf("run-record observation mismatch: run_start.kogen_version = %q, want %q", got, wantVersion)
		}

	case "shape-run":
		slug := argOr(1, rrDefaultSlug)
		wantCmd := argOr(2, "shape")
		wantIntent := argOr(3, slug)
		e, wantVersion, res, _, _ := rrRunShape(t, slug)
		runID, ok := res["run"].(string)
		if !ok || runID == "" {
			t.Fatalf("run-record observation mismatch: shape.json missing run field: %v", res)
		}
		rec := rrReadNDJSON(t, filepath.Join(e.root, ".kogen", "local", "records", runID+".ndjson"))
		if len(rec) == 0 || rec[0]["event"] != "run_start" {
			t.Fatalf("run-record observation mismatch: shape record %s does not start with run_start", runID)
		}
		if got, _ := rec[0]["command"].(string); got != wantCmd {
			t.Fatalf("run-record observation mismatch: shape run_start.command = %q, want %q", got, wantCmd)
		}
		if got, _ := rec[0]["intent"].(string); got != wantIntent {
			t.Fatalf("run-record observation mismatch: shape run_start.intent = %q, want %q", got, wantIntent)
		}
		if got, _ := rec[0]["kogen_version"].(string); got != wantVersion {
			t.Fatalf("run-record observation mismatch: shape run_start.kogen_version = %q, want %q", got, wantVersion)
		}

	case "refused-build":
		slug := argOr(1, rrDefaultSlug)
		e := newRREnv(t, slug, true, "")
		oldDir := filepath.Join(e.root, ".kogen", "local", "records")
		if err := os.MkdirAll(oldDir, 0o700); err != nil {
			t.Fatal(err)
		}
		oldLine := `{"v":1,"run":"aaaaaaaa","seq":1,"at":"2026-12-20T00:00:00.000000Z","stage":"","event":"run_start","command":"build","intent":"` + slug + `"}` + "\n"
		if err := os.WriteFile(filepath.Join(oldDir, "aaaaaaaa.ndjson"), []byte(oldLine), 0o600); err != nil {
			t.Fatal(err)
		}
		code, _, _ := e.kogen("intent", "build", slug, "--project", e.root)
		if code == 0 {
			t.Fatalf("run-record observation mismatch: unapproved build unexpectedly exited 0")
		}
		res := rrReadJSON(t, filepath.Join(e.root, ".kogen", "local", "results", slug, "build.json"))
		if res["outcome"] != "refused" {
			t.Fatalf("run-record observation mismatch: refused build outcome = %v, want \"refused\"", res["outcome"])
		}
		if val, exists := res["run"]; exists {
			t.Fatalf("run-record observation mismatch: refused build.json unexpectedly contains run = %v", val)
		}

	case "spec-coverage":
		docPath := argOr(1, "spec/reference/run-record.md")
		raw, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(docPath)))
		if err != nil {
			t.Fatalf("run-record observation mismatch: %s missing: %v", docPath, err)
		}
		_, _, _, buildRec := rrRunLandedBuild(t, rrDefaultSlug)
		_, _, _, _, shapeRec := rrRunShape(t, rrDefaultSlug)
		if err := rrCheckSpecDoc(string(raw), buildRec, shapeRec); err != nil {
			t.Fatalf("run-record observation mismatch: %v", err)
		}

	case "spec-prose-links":
		wantPath := argOr(1, ".kogen/local/records")
		bRaw, err := os.ReadFile(filepath.Join("..", "spec", "prose", "04-building.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(rrClause(string(bRaw), "LOOP-10"), wantPath) {
			t.Fatalf("run-record observation mismatch: LOOP-10 in spec/prose/04-building.md does not contain %s", wantPath)
		}
		rRaw, err := os.ReadFile(filepath.Join("..", "spec", "prose", "06-reviewing.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(rrClause(string(rRaw), "REV-7"), wantPath) {
			t.Fatalf("run-record observation mismatch: REV-7 in spec/prose/06-reviewing.md does not contain %s", wantPath)
		}

	case "spec-control-good", "spec-control-bad":
		_, _, _, buildRec := rrRunLandedBuild(t, rrDefaultSlug)
		_, _, _, _, shapeRec := rrRunShape(t, rrDefaultSlug)
		doc := rrNoTelemetry + "\n" +
			"v run seq at stage event\n" +
			"run_start arch command head intent kogen_version lineup tool tool_version model effort os parent root\n" +
			"run_end checks command wall_ms exit source error_class failed_stage first_error outcome rounds tool_calls count refused failed elapsed_ms usage input cached write output reasoning unknown_requests waits\n" +
			"model_turn role round model effort wall_ms usage\n" +
			"tool_use role round name elapsed_ms status\n" +
			"check_run name command wall_ms exit source\n" +
			"round n wall_ms gates feedback checks_ms model_ms\n" +
			"wait kind wall_ms\n" +
			"allowance name fraction\n"
		if mode == "spec-control-bad" {
			doc = strings.ReplaceAll(doc, "elapsed_ms", "")
		}
		if err := rrCheckSpecDoc(doc, buildRec, shapeRec); err != nil {
			t.Fatalf("run-record observation mismatch: %v", err)
		}

	default:
		t.Fatalf("unknown mode %q", mode)
	}
}
