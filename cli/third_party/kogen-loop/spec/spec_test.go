//go:build spec

package spec_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/KogenAI/kogen-loop/api"
	"github.com/KogenAI/kogen-loop/loop"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

var (
	specBinPath string
	specBinDir  string
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "kogen-loop-spec-bin-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "mkdtemp: %v\n", err)
		os.Exit(1)
	}
	specBinDir = dir
	specBinPath = filepath.Join(dir, "kogen-loop")
	cmd := exec.Command("go", "build", "-trimpath", "-o", specBinPath, "../cmd/kogen-loop")
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build cmd/kogen-loop: %v\n%s\n", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type specWorld struct {
	t            *testing.T
	home         string
	tmp          string
	root         string
	fake         *fakeResponsesServer
	checks       map[string]error
	observations map[string]any
}

func newSpecWorld(t *testing.T) *specWorld {
	t.Helper()
	return &specWorld{
		t:            t,
		home:         t.TempDir(),
		tmp:          t.TempDir(),
		root:         t.TempDir(),
		checks:       map[string]error{},
		observations: map[string]any{},
	}
}

func (w *specWorld) record(key string, err error) {
	if err != nil {
		if prev := w.checks[key]; prev != nil {
			w.checks[key] = fmt.Errorf("%v; %v", prev, err)
		} else {
			w.checks[key] = err
		}
	} else if _, ok := w.checks[key]; !ok {
		w.checks[key] = nil
	}
}

func (w *specWorld) requireCheck(t *testing.T, key string) {
	t.Helper()
	err, ok := w.checks[key]
	if !ok {
		t.Fatalf("check %q was never executed", key)
	}
	if err != nil {
		t.Fatalf("check %q failed: %v", key, err)
	}
}

func (w *specWorld) signInChatGPT() {
	w.t.Helper()
	dir := filepath.Join(w.home, ".kogen", "credentials")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		w.t.Fatal(err)
	}
	cred, _ := json.Marshal(map[string]any{
		"client_id":     "oaiapp_specfixture",
		"access_token":  "fake-spec-access-token",
		"refresh_token": "fake-spec-refresh-token",
		"expires_at":    time.Now().Unix() + 3600,
	})
	if err := os.WriteFile(filepath.Join(dir, "chatgpt.json"), cred, 0o600); err != nil {
		w.t.Fatal(err)
	}
}

func (w *specWorld) env() []string {
	provURL := "http://127.0.0.1:9"
	if w.fake != nil {
		provURL = w.fake.srv.URL
	}
	return []string{
		"HOME=" + w.home,
		"TMPDIR=" + w.tmp,
		"PATH=" + os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"KOGEN_PROVIDER_URL=" + provURL,
		"KOGEN_AUTH_URL=http://127.0.0.1:9",
	}
}

func (w *specWorld) isolatedSession(root string) *sys.Session {
	return sys.NewWith([]string{
		"HOME=" + w.home,
		"TMPDIR=" + w.tmp,
		"PATH=" + os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"KOGEN_PROVIDER_URL=http://127.0.0.1:9",
		"KOGEN_AUTH_URL=http://127.0.0.1:9",
	}, root)
}

func (w *specWorld) providerSession(providerURL string) *sys.Session {
	return sys.NewWith([]string{
		"HOME=" + w.home,
		"TMPDIR=" + w.tmp,
		"PATH=" + os.Getenv("PATH"),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"KOGEN_PROVIDER_URL=" + providerURL,
		"KOGEN_AUTH_URL=http://127.0.0.1:9",
	}, w.root)
}

func (w *specWorld) baseTask(over map[string]any) map[string]any {
	task := map[string]any{
		"protocol":         api.Protocol,
		"root":             w.root,
		"role":             map[string]any{"provider": "chatgpt", "model": "spec-model", "effort": "medium", "base_url": ""},
		"instructions":     "",
		"goal":             "true",
		"prompt":           "complete the task",
		"tools":            []any{"read_file", "write_file", "list_files", "search_text", "shell"},
		"protected":        []any{},
		"excluded":         []any{},
		"terminal":         []any{"finish"},
		"deadline_seconds": 0,
		"session":          map[string]any{"dir": "", "resume": false},
		"requires":         []any{},
	}
	for k, v := range over {
		task[k] = v
	}
	return task
}

type cliRunResult struct {
	exit   int
	stdout string
	stderr string
	events []map[string]any
}

func (w *specWorld) execCLI(stdin []byte, args ...string) cliRunResult {
	w.t.Helper()
	return w.execCLIWithEnv(w.env(), stdin, args...)
}

func (w *specWorld) execCLIWithEnv(env []string, stdin []byte, args ...string) cliRunResult {
	w.t.Helper()
	cmd := exec.Command(specBinPath, args...)
	cmd.Dir = w.root
	cmd.Env = env
	cmd.Stdin = bytes.NewReader(stdin)
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			exitCode = ee.ExitCode()
		} else {
			w.t.Fatalf("exec %v: %v", args, err)
		}
	}
	res := cliRunResult{exit: exitCode, stdout: outBuf.String(), stderr: errBuf.String()}
	if len(args) > 0 && args[0] == "run" && strings.TrimSpace(res.stdout) != "" {
		sc := bufio.NewScanner(strings.NewReader(res.stdout))
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			var ev map[string]any
			if jerr := json.Unmarshal(sc.Bytes(), &ev); jerr == nil {
				res.events = append(res.events, ev)
			}
		}
	}
	return res
}

type fakeExchange struct {
	items   []map[string]any
	usage   map[string]any
	id      string
	status  int
	hang    bool
	handler func(w http.ResponseWriter, r *http.Request, body map[string]any)
}

type fakeResponsesServer struct {
	srv    *httptest.Server
	mu     sync.Mutex
	script []fakeExchange
	next   int
	bodies []map[string]any
	count  int
}

func newFakeResponsesServer(t *testing.T, script []fakeExchange) *fakeResponsesServer {
	t.Helper()
	f := &fakeResponsesServer{script: script}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeResponsesServer) setScript(script []fakeExchange) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.script = script
	f.next = 0
}

func (f *fakeResponsesServer) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.count
}

func (f *fakeResponsesServer) lastBodies() []map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.bodies)
}

func (f *fakeResponsesServer) serve(w http.ResponseWriter, r *http.Request) {
	raw, _ := io.ReadAll(r.Body)
	var body map[string]any
	_ = json.Unmarshal(raw, &body)
	f.mu.Lock()
	f.count++
	f.bodies = append(f.bodies, body)
	i := f.next
	f.next++
	var ex fakeExchange
	has := i < len(f.script)
	if has {
		ex = f.script[i]
	}
	f.mu.Unlock()
	if !has {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		fmt.Fprint(w, `{"error":{"message":"no exchange","code":"invalid_request_error"}}`)
		return
	}
	if ex.handler != nil {
		ex.handler(w, r, body)
		return
	}
	if ex.hang {
		select {
		case <-r.Context().Done():
		case <-time.After(15 * time.Second):
		}
		return
	}
	if ex.status != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(ex.status)
		fmt.Fprint(w, `{"error":{"message":"scripted error","code":"invalid_request_error"}}`)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	frame := func(v any) {
		b, _ := json.Marshal(v)
		fmt.Fprintf(w, "data: %s\n\n", b)
	}
	for idx, it := range ex.items {
		frame(map[string]any{"type": "response.output_item.done", "output_index": idx, "item": it})
	}
	resp := map[string]any{"status": "completed"}
	if ex.id != "" {
		resp["id"] = ex.id
	}
	if ex.usage != nil {
		resp["usage"] = ex.usage
	}
	frame(map[string]any{"type": "response.completed", "response": resp})
}

func fnCall(id, name string, args map[string]any) map[string]any {
	b, _ := json.Marshal(args)
	return map[string]any{"type": "function_call", "call_id": id, "name": name, "arguments": string(b)}
}

func msgItem(text string) map[string]any {
	return map[string]any{
		"type":    "message",
		"id":      "msg-spec",
		"role":    "assistant",
		"content": []any{map[string]any{"type": "output_text", "text": text, "annotations": []any{}}},
	}
}

func completeUsage(in, cached, out, reasoning int) map[string]any {
	return map[string]any{
		"input_tokens":          in,
		"input_tokens_details":  map[string]any{"cached_tokens": cached},
		"output_tokens":         out,
		"output_tokens_details": map[string]any{"reasoning_tokens": reasoning},
	}
}

func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	runGit := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + dir,
			"GIT_CONFIG_GLOBAL=/dev/null",
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=spec",
			"GIT_AUTHOR_EMAIL=spec@example.com",
			"GIT_COMMITTER_NAME=spec",
			"GIT_COMMITTER_EMAIL=spec@example.com",
		}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	runGit("init", "-q")
}

func hasText(m map[string]any, keys ...string) bool {
	for _, k := range keys {
		if v, ok := m[k].(string); !ok || v == "" {
			return false
		}
	}
	return true
}

func openHolderPipe(path string) (int, error) {
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		return -1, err
	}
	return syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
}

func pipeHeld(fd int) bool {
	var b [1]byte
	_, err := syscall.Read(fd, b[:])
	return errors.Is(err, syscall.EAGAIN)
}

func pidGone(pid int, limit time.Duration) bool {
	deadline := time.Now().Add(limit)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func firstProfileFor(t *testing.T, prov string) provider.Profile {
	t.Helper()
	for _, p := range provider.Profiles().Profiles {
		if p.Provider == prov {
			return p
		}
	}
	t.Fatalf("no profile found for provider %s", prov)
	return provider.Profile{}
}

func checkEventStreamInvariants(r cliRunResult) error {
	if len(r.events) == 0 {
		return fmt.Errorf("no events emitted (stderr: %s)", r.stderr)
	}
	rawLines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	if len(rawLines) != len(r.events) {
		return fmt.Errorf("stdout lines %d != parsed JSON events %d", len(rawLines), len(r.events))
	}
	endedCount := 0
	for i, ev := range r.events {
		if ev["protocol"] != api.Protocol {
			return fmt.Errorf("event %d protocol=%v", i+1, ev["protocol"])
		}
		seq, ok := ev["seq"].(float64)
		if !ok || int(seq) != i+1 {
			return fmt.Errorf("event %d seq=%v want %d", i+1, ev["seq"], i+1)
		}
		ts, _ := ev["time"].(string)
		parsed, err := time.Parse(time.RFC3339, ts)
		if err != nil || !strings.HasSuffix(ts, "Z") || parsed.Location() != time.UTC {
			return fmt.Errorf("event %d invalid RFC3339 UTC time %q", i+1, ts)
		}
		if ev["type"] == api.EventSessionEnded {
			endedCount++
		}
	}
	if endedCount != 1 {
		return fmt.Errorf("session.ended count=%d want 1", endedCount)
	}
	last := r.events[len(r.events)-1]
	if last["type"] != api.EventSessionEnded {
		return fmt.Errorf("last event=%v want session.ended", last["type"])
	}
	if int(last["exit"].(float64)) != r.exit {
		return fmt.Errorf("session.ended exit=%v want %d", last["exit"], r.exit)
	}
	return nil
}

func findEvent(events []map[string]any, typ string) map[string]any {
	for _, ev := range events {
		if ev["type"] == typ {
			return ev
		}
	}
	return nil
}

func allEvents(events []map[string]any, typ string) []map[string]any {
	var out []map[string]any
	for _, ev := range events {
		if ev["type"] == typ {
			out = append(out, ev)
		}
	}
	return out
}

func TestLivingSpec(t *testing.T) {
	reqs, proseFiles := loadProseRequirements(t)
	scenarios, featureFiles := parseFeatureFiles(t)
	checkReadmeListsFiles(t, proseFiles, featureFiles)
	verifyTraceability(t, reqs, scenarios)

	defs := registerStepDefs()
	bound := make([][]*stepDef, len(scenarios))
	groups := make([][][]string, len(scenarios))
	for i, sc := range scenarios {
		bound[i] = make([]*stepDef, len(sc.steps))
		groups[i] = make([][]string, len(sc.steps))
		for j, st := range sc.steps {
			d, m, err := matchStep(defs, st)
			if err != nil {
				t.Fatalf("%s:%d: %v", sc.file, st.line, err)
			}
			bound[i][j] = d
			groups[i][j] = m
		}
	}

	t.Cleanup(func() {
		if t.Failed() {
			return
		}
		var unused []string
		for _, d := range defs {
			if d.hits.Load() == 0 {
				unused = append(unused, d.raw)
			}
		}
		if len(unused) > 0 {
			t.Fatalf("unused step definitions: %s", strings.Join(unused, "; "))
		}
	})

	for i, sc := range scenarios {
		i, sc := i, sc
		t.Run(sc.file+"/"+sc.name, func(t *testing.T) {
			t.Parallel()
			w := newSpecWorld(t)
			for j, st := range sc.steps {
				bound[i][j].hits.Add(1)
				bound[i][j].fn(t, w, groups[i][j], st)
			}
		})
	}
}

func step(pattern string, fn func(t *testing.T, w *specWorld, m []string, st gherkinStep)) *stepDef {
	return &stepDef{pattern: regexp.MustCompile("^" + pattern + "$"), raw: pattern, fn: fn}
}

func registerStepDefs() []*stepDef {
	var defs []*stepDef
	defs = append(defs, registerCLIAndLoopSteps()...)
	defs = append(defs, registerToolsAndProviderSteps()...)
	return defs
}

func registerCLIAndLoopSteps() []*stepDef {
	return []*stepDef{
		step(`an isolated kogen-loop workspace`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {}),
		step(`an isolated kogen-loop workspace with a fake provider`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.signInChatGPT()
			w.fake = newFakeResponsesServer(t, nil)
		}),
		step(`an isolated kogen-loop workspace with a hanging fake provider`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.signInChatGPT()
			w.fake = newFakeResponsesServer(t, []fakeExchange{{hang: true}})
		}),
		step(`an isolated Go library workspace`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {}),

		step(`I check CLI help, capabilities, version, and invalid command invocations`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			var helpErr error
			for _, arg := range []string{"--help", "-h", "help"} {
				r := w.execCLI(nil, arg)
				if r.exit != 0 || !strings.Contains(strings.ToLower(r.stdout), "usage:") || r.stderr != "" {
					helpErr = fmt.Errorf("%s: exit=%d stdout=%q stderr=%q", arg, r.exit, r.stdout, r.stderr)
				}
			}
			w.record("cli1-help", helpErr)

			capRes := w.execCLI(nil, "capabilities", "--json")
			var capObj api.Capabilities
			var capErr error
			if capRes.exit != 0 {
				capErr = fmt.Errorf("exit=%d stderr=%q", capRes.exit, capRes.stderr)
			} else if err := json.Unmarshal([]byte(capRes.stdout), &capObj); err != nil {
				capErr = err
			} else {
				for _, p := range []string{"chatgpt", "supergrok", "anthropic", "openai-compatible", "messages-compatible"} {
					if !slices.Contains(capObj.Providers, p) {
						capErr = fmt.Errorf("missing provider %q in %v", p, capObj.Providers)
					}
				}
				for _, tl := range []string{"read_file", "write_file", "replace_text", "list_files", "search_text", "shell", "view_image", "documentation"} {
					if !slices.Contains(capObj.Tools, tl) {
						capErr = fmt.Errorf("missing tool %q in %v", tl, capObj.Tools)
					}
				}
				if capObj.Protocol != api.Protocol || capObj.Library != api.Library || capObj.Version == "" ||
					!slices.Equal(capObj.TerminalDefault, []string{"finish"}) ||
					capObj.SessionResume != "transcript" ||
					!slices.Equal(capObj.ContextPolicies, []string{"condense_over_budget"}) ||
					capObj.Usage != "provider" || !capObj.Images || capObj.Subagents || !capObj.Compaction {
					capErr = fmt.Errorf("unexpected capabilities: %+v", capObj)
				}
			}
			w.record("cli1-cap", capErr)

			verRes := w.execCLI(nil, "version")
			var verErr error
			if verRes.exit != 0 || strings.TrimSpace(verRes.stdout) != "kogen-loop "+capObj.Version {
				verErr = fmt.Errorf("version exit=%d stdout=%q want %q", verRes.exit, verRes.stdout, "kogen-loop "+capObj.Version)
			}
			w.record("cli1-ver", verErr)

			var badCmdErr error
			for _, argv := range [][]string{{}, {"unknown"}, {"capabilities"}, {"version", "extra"}} {
				r := w.execCLI(nil, argv...)
				if r.exit != api.ExitInvalid || r.stdout != "" || !strings.Contains(strings.ToLower(r.stderr), "usage:") {
					badCmdErr = fmt.Errorf("argv %v: exit=%d stdout=%q stderr=%q", argv, r.exit, r.stdout, r.stderr)
				}
			}
			w.record("cli1-badcmd", badCmdErr)

			validTaskPath := filepath.Join(w.tmp, "valid-task.json")
			_ = os.WriteFile(validTaskPath, mustJSON(w.baseTask(nil)), 0o600)
			var badRunErr error
			for _, argv := range [][]string{{"run"}, {"run", "--task", validTaskPath, "--task", validTaskPath}, {"run", "--task", validTaskPath, "extra"}} {
				r := w.execCLI(nil, argv...)
				if err := checkEventStreamInvariants(r); err != nil {
					badRunErr = fmt.Errorf("argv %v: %v", argv, err)
					continue
				}
				ev := findEvent(r.events, api.EventError)
				if r.exit != api.ExitInvalid || ev == nil || ev["class"] != api.ErrClassLoop || ev["reason"] != api.ErrInvalidTask {
					badRunErr = fmt.Errorf("argv %v: exit=%d err=%v", argv, r.exit, ev)
				}
			}
			w.record("cli1-badrun", badRunErr)
		}),
		step(`help exits 0 with the usage line on stdout`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli1-help")
		}),
		step(`capabilities --json works offline and reports the v1 providers, tools, and flags`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli1-cap")
		}),
		step(`version exits 0 matching the capabilities version label`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli1-ver")
		}),
		step(`invalid subcommands exit 2 with usage on stderr and empty stdout`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli1-badcmd")
		}),
		step(`invalid run flag combinations emit loop/invalid_task and exit 2`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli1-badrun")
		}),

		step(`I submit invalid, foreign-protocol, and unsupported-capability tasks to kogen-loop run`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			validBytes, _ := json.Marshal(w.baseTask(nil))
			noGoal := w.baseTask(nil)
			delete(noGoal, "goal")
			fileRoot := filepath.Join(w.root, "afile")
			_ = os.WriteFile(fileRoot, []byte("x"), 0o644)
			cases := []struct {
				name   string
				raw    []byte
				reason string
			}{
				{"empty", []byte("   "), api.ErrInvalidTask},
				{"foreign-protocol", mustJSON(w.baseTask(map[string]any{"protocol": "kogen-loop/v99"})), api.ErrUnsupportedProtocol},
				{"duplicate-key", []byte(strings.Replace(string(validBytes), `"protocol":"kogen-loop/v1"`, `"protocol":"kogen-loop/v1","protocol":"kogen-loop/v1"`, 1)), api.ErrInvalidTask},
				{"wrong-case", []byte(strings.Replace(string(validBytes), `"protocol"`, `"Protocol"`, 1)), api.ErrInvalidTask},
				{"wrong-case-nested", []byte(strings.Replace(string(validBytes), `"provider"`, `"Provider"`, 1)), api.ErrInvalidTask},
				{"unknown-field", mustJSON(w.baseTask(map[string]any{"unexpected": true})), api.ErrInvalidTask},
				{"trailing-json", append(slices.Clone(validBytes), []byte(` {}`)...), api.ErrInvalidTask},
				{"missing-root", mustJSON(w.baseTask(map[string]any{"root": ""})), api.ErrInvalidTask},
				{"nonexistent-root", mustJSON(w.baseTask(map[string]any{"root": filepath.Join(w.tmp, "no-such-root")})), api.ErrInvalidTask},
				{"file-root", mustJSON(w.baseTask(map[string]any{"root": fileRoot})), api.ErrInvalidTask},
				{"empty-prompt", mustJSON(w.baseTask(map[string]any{"prompt": ""})), api.ErrInvalidTask},
				{"missing-provider", mustJSON(w.baseTask(map[string]any{"role": map[string]any{"provider": "", "model": "m"}})), api.ErrInvalidTask},
				{"unknown-provider", mustJSON(w.baseTask(map[string]any{"role": map[string]any{"provider": "nope", "model": "m"}})), api.ErrInvalidTask},
				{"missing-goal", mustJSON(noGoal), api.ErrInvalidTask},
				{"blank-goal", mustJSON(w.baseTask(map[string]any{"goal": "   "})), api.ErrInvalidTask},
				{"neg-deadline", mustJSON(w.baseTask(map[string]any{"deadline_seconds": -1})), api.ErrInvalidTask},
				{"overflow-deadline", mustJSON(w.baseTask(map[string]any{"deadline_seconds": math.MaxInt64/int64(time.Second) + 1})), api.ErrInvalidTask},
				{"resume-no-dir", mustJSON(w.baseTask(map[string]any{"session": map[string]any{"dir": "", "resume": true}})), api.ErrInvalidTask},
				{"unsupported-cap", mustJSON(w.baseTask(map[string]any{"requires": []any{"subagents"}})), api.ErrUnsupportedCapability},
				{"unknown-cap", mustJSON(w.baseTask(map[string]any{"requires": []any{"unknown_capability"}})), api.ErrUnsupportedCapability},
			}
			var fail error
			for _, tc := range cases {
				r := w.execCLI(tc.raw, "run", "--task", "-")
				if err := checkEventStreamInvariants(r); err != nil {
					fail = fmt.Errorf("%s: %v", tc.name, err)
					break
				}
				ev := findEvent(r.events, api.EventError)
				end := r.events[len(r.events)-1]
				if r.exit != api.ExitInvalid || ev == nil || ev["class"] != api.ErrClassLoop || ev["reason"] != tc.reason || end["status"] != api.StatusFailed || int(ev["seq"].(float64)) >= int(end["seq"].(float64)) {
					fail = fmt.Errorf("%s: exit=%d err=%v end=%v want reason=%s", tc.name, r.exit, ev, end, tc.reason)
					break
				}
			}
			if fail == nil {
				rMiss := w.execCLI(nil, "run", "--task", filepath.Join(w.tmp, "missing-task.json"))
				ev := findEvent(rMiss.events, api.EventError)
				var end map[string]any
				if len(rMiss.events) > 0 {
					end = rMiss.events[len(rMiss.events)-1]
				}
				if err := checkEventStreamInvariants(rMiss); err != nil || rMiss.exit != api.ExitInvalid || ev == nil || ev["class"] != api.ErrClassLoop || ev["reason"] != api.ErrInvalidTask || end["status"] != api.StatusFailed {
					fail = fmt.Errorf("missing task file: exit=%d err=%v end=%v inv=%v", rMiss.exit, ev, end, err)
				}
			}
			w.record("cli2-refusals", fail)
			if w.fake.requestCount() != 0 {
				w.record("cli2-zero", fmt.Errorf("got %d provider requests, want 0", w.fake.requestCount()))
			} else {
				w.record("cli2-zero", nil)
			}
		}),
		step(`every rejected task exits 2 with the expected loop error reason and session.ended`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli2-refusals")
		}),
		step(`the fake provider received zero requests`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli2-zero")
		}),

		step(`I run a two-turn task whose goal passes after a tool call`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.fake.setScript([]fakeExchange{
				{
					id:    "resp-1",
					items: []map[string]any{fnCall("c1", "write_file", map[string]any{"path": "a.txt", "content": "one"})},
					usage: completeUsage(10, 2, 5, 1),
				},
				{
					id: "resp-2",
					items: []map[string]any{
						fnCall("c2", "write_file", map[string]any{"path": "b.txt", "content": "two"}),
						fnCall("c3", "finish", map[string]any{"summary": "done"}),
					},
					usage: completeUsage(20, 4, 8, 2),
				},
			})
			task := w.baseTask(map[string]any{"goal": "test -f a.txt && test -f b.txt"})
			r := w.execCLI(mustJSON(task), "run", "--task", "-")
			var streamErr error
			if err := checkEventStreamInvariants(r); err != nil {
				streamErr = err
			} else if r.exit != 0 {
				streamErr = fmt.Errorf("exit=%d stderr=%s stdout=%s", r.exit, r.stderr, r.stdout)
			} else {
				started := findEvent(r.events, api.EventSessionStarted)
				roundEnded := findEvent(r.events, api.EventRoundEnded)
				ended := r.events[len(r.events)-1]
				usageMap, _ := roundEnded["usage"].(map[string]any)
				if started == nil || !hasText(started, "session_id", "capabilities_digest") || started["resumed"] != false {
					streamErr = fmt.Errorf("bad session.started: %v", started)
				} else if roundEnded == nil || int(roundEnded["requests"].(float64)) != 2 || roundEnded["ending"] != api.EndingTerminal {
					streamErr = fmt.Errorf("bad round.ended: %v", roundEnded)
				} else if usageMap == nil || usageMap["state"] != api.UsageComplete || int(usageMap["input"].(float64)) != 30 || int(usageMap["cached"].(float64)) != 6 || int(usageMap["output"].(float64)) != 13 || int(usageMap["reasoning"].(float64)) != 3 {
					streamErr = fmt.Errorf("bad round.ended usage: %v", usageMap)
				} else if ended["status"] != api.StatusEnded {
					streamErr = fmt.Errorf("bad session.ended: %v", ended)
				} else if len(allEvents(r.events, api.EventRequestStarted)) != 2 || len(allEvents(r.events, api.EventRequestAttempt)) != 2 || len(allEvents(r.events, api.EventToolCall)) != 3 || len(allEvents(r.events, api.EventToolResult)) != 2 {
					streamErr = fmt.Errorf("unexpected event counts: req=%d att=%d call=%d res=%d",
						len(allEvents(r.events, api.EventRequestStarted)), len(allEvents(r.events, api.EventRequestAttempt)),
						len(allEvents(r.events, api.EventToolCall)), len(allEvents(r.events, api.EventToolResult)))
				} else {
					for _, tc := range allEvents(r.events, api.EventToolCall) {
						if !hasText(tc, "call_id", "name", "arguments_sha256") {
							streamErr = fmt.Errorf("incomplete tool.call: %v", tc)
						}
					}
					for _, tr := range allEvents(r.events, api.EventToolResult) {
						if !hasText(tr, "call_id", "name", "result_sha256") || tr["bytes"] == nil || tr["cut"] != false {
							streamErr = fmt.Errorf("incomplete tool.result: %v", tr)
						}
					}
				}
			}
			w.record("cli3-stream", streamErr)

			var timingErr error
			timings := allEvents(r.events, api.EventTurnTiming)
			resps := allEvents(r.events, api.EventResponse)
			tResults := allEvents(r.events, api.EventToolResult)
			if len(timings) != 2 || len(resps) != 2 {
				timingErr = fmt.Errorf("timings=%d resps=%d want 2", len(timings), len(resps))
			} else {
				for _, resp := range resps {
					if v, ok := resp["model_ms"].(float64); !ok || v < 0 || math.Trunc(v) != v {
						timingErr = fmt.Errorf("bad model_ms in %v", resp)
					}
				}
				for _, tr := range tResults {
					if v, ok := tr["elapsed_ms"].(float64); !ok || v < 0 || math.Trunc(v) != v {
						timingErr = fmt.Errorf("bad elapsed_ms in %v", tr)
					}
				}
				for idx, tt := range timings {
					for _, k := range []string{"wall_ms", "provider_wait_ms", "backoff_ms", "tool_wall_ms", "overhead_ms"} {
						if v, ok := tt[k].(float64); !ok || v < 0 || math.Trunc(v) != v {
							timingErr = fmt.Errorf("turn %d bad %s=%v", idx+1, k, tt[k])
						}
					}
					if _, ok := tt["tool_ms"].(map[string]any); !ok {
						timingErr = fmt.Errorf("turn %d missing tool_ms map", idx+1)
					}
				}
				ended := r.events[len(r.events)-1]
				et, _ := ended["timing"].(map[string]any)
				if et == nil {
					timingErr = fmt.Errorf("session.ended missing timing")
				} else if v, ok := et["session_wall_ms"].(float64); !ok || v < 0 || math.Trunc(v) != v {
					timingErr = fmt.Errorf("bad session_wall_ms: %v", et)
				}
				for idx, ev := range r.events {
					if ev["type"] == api.EventRequestStarted && int(ev["n"].(float64)) == 2 {
						if idx == 0 || r.events[idx-1]["type"] != api.EventTurnTiming {
							timingErr = fmt.Errorf("turn 1 turn.timing not immediately before request 2")
						}
					}
					if ev["type"] == api.EventRoundEnded {
						if idx == 0 || r.events[idx-1]["type"] != api.EventTurnTiming {
							timingErr = fmt.Errorf("turn 2 turn.timing not immediately before round.ended")
						}
					}
				}
			}
			w.record("cli3-timing", timingErr)

			var secretErr error
			if strings.Contains(r.stdout, "fake-spec-access-token") || strings.Contains(r.stdout, "fake-spec-refresh-token") {
				secretErr = errors.New("ChatGPT credential leaked into completed stdout events")
			}
			if secretErr == nil {
				w.fake.setScript([]fakeExchange{{
					handler: func(rw http.ResponseWriter, _ *http.Request, _ map[string]any) {
						rw.Header().Set("Content-Type", "application/json")
						rw.WriteHeader(400)
						fmt.Fprint(rw, `{"error":{"code":"invalid_request_error","message":"rejected fake-spec-access-token"}}`)
					},
				}})
				rErr := w.execCLI(mustJSON(w.baseTask(nil)), "run", "--task", "-")
				if inv := checkEventStreamInvariants(rErr); inv != nil {
					secretErr = fmt.Errorf("chatgpt 400 stream: %v", inv)
				} else if rErr.exit != api.ExitFailed {
					secretErr = fmt.Errorf("chatgpt 400 exit=%d want 1", rErr.exit)
				} else if strings.Contains(rErr.stdout, "fake-spec-access-token") || strings.Contains(rErr.stdout, "fake-spec-refresh-token") {
					secretErr = errors.New("ChatGPT credential leaked into 400 error events")
				}
			}
			if secretErr == nil {
				const anthSecret = "sk-spec-anth-secret"
				homeAnth := t.TempDir()
				_ = os.MkdirAll(filepath.Join(homeAnth, ".kogen", "credentials"), 0o700)
				_ = os.WriteFile(filepath.Join(homeAnth, ".kogen", "credentials", "anthropic.json"), []byte(`{"provider":"anthropic","api_key":"`+anthSecret+`"}`), 0o600)
				anthReq := 0
				anthSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, _ *http.Request) {
					anthReq++
					if anthReq == 1 {
						rw.Header().Set("Request-Id", "req-"+anthSecret)
						rw.Header().Set("Content-Type", "text/event-stream")
						fmt.Fprintf(rw, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg-%s\",\"model\":\"m-%s\",\"usage\":{\"input_tokens\":5,\"cache_read_input_tokens\":0,\"cache_creation_input_tokens\":0,\"output_tokens\":0}}}\n\n", anthSecret, anthSecret)
						fmt.Fprint(rw, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
						fmt.Fprint(rw, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"done\"}}\n\n")
						fmt.Fprint(rw, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
						fmt.Fprint(rw, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":2}}\n\n")
						fmt.Fprint(rw, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
						return
					}
					rw.Header().Set("Content-Type", "application/json")
					rw.WriteHeader(400)
					fmt.Fprintf(rw, `{"error":{"type":"invalid_request_error","message":"bad key %s"}}`, anthSecret)
				}))
				t.Cleanup(anthSrv.Close)
				anthProf := firstProfileFor(t, "anthropic")
				anthEnv := []string{
					"HOME=" + homeAnth,
					"TMPDIR=" + w.tmp,
					"PATH=" + os.Getenv("PATH"),
					"GIT_CONFIG_GLOBAL=/dev/null",
					"GIT_CONFIG_NOSYSTEM=1",
					"KOGEN_PROVIDER_URL=" + anthSrv.URL,
					"KOGEN_AUTH_URL=http://127.0.0.1:9",
				}
				anthTask := w.baseTask(map[string]any{
					"role": map[string]any{"provider": "anthropic", "model": anthProf.Model, "effort": "medium", "base_url": ""},
				})
				rAnthOK := w.execCLIWithEnv(anthEnv, mustJSON(anthTask), "run", "--task", "-")
				rAnthErr := w.execCLIWithEnv(anthEnv, mustJSON(anthTask), "run", "--task", "-")
				if inv := checkEventStreamInvariants(rAnthOK); inv != nil || rAnthOK.exit != 0 {
					secretErr = fmt.Errorf("anthropic ok exit=%d inv=%v", rAnthOK.exit, inv)
				} else if inv := checkEventStreamInvariants(rAnthErr); inv != nil || rAnthErr.exit != api.ExitFailed {
					secretErr = fmt.Errorf("anthropic 400 exit=%d inv=%v", rAnthErr.exit, inv)
				} else if strings.Contains(rAnthOK.stdout, anthSecret) || strings.Contains(rAnthErr.stdout, anthSecret) {
					secretErr = errors.New("Anthropic API key leaked into stdout events")
				}
			}
			w.record("cli3-secret", secretErr)

			var envErr error
			for _, k := range []string{"protocol", "seq", "time", "type"} {
				_, err := json.Marshal(api.Event{
					Protocol: api.Protocol, Seq: 1, Time: "2026-01-01T00:00:00Z", Type: "test",
					Fields: map[string]any{k: "collision"},
				})
				if err == nil {
					envErr = fmt.Errorf("api.Event.MarshalJSON allowed envelope collision on %q", k)
				}
			}
			w.record("cli3-envelope", envErr)
		}),
		step(`stdout emits a gapless RFC 3339 UTC kogen-loop/v1 event stream ending with session.ended exit 0`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli3-stream")
		}),
		step(`every turn emits turn.timing with non-negative timing fields and response carries model_ms`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli3-timing")
		}),
		step(`ChatGPT tokens and Anthropic API keys never appear in emitted events on completed runs or 4xx refusals`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli3-secret")
		}),
		step(`api.Event marshaling refuses fields colliding with envelope keys`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli3-envelope")
		}),

		step(`I persist a completed session round, resume it, test mismatch refusals, and run a failing round`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			sessDir := filepath.Join(w.tmp, "sess-new")
			task1Path := filepath.Join(w.tmp, "task1.json")
			_ = os.WriteFile(task1Path, mustJSON(w.baseTask(map[string]any{
				"session": map[string]any{"dir": sessDir, "resume": false},
			})), 0o600)
			w.fake.setScript([]fakeExchange{
				{id: "r1", items: []map[string]any{fnCall("f1", "finish", map[string]any{"summary": "r1"})}},
				{id: "r2", items: []map[string]any{msgItem("resumed ok")}},
			})
			r1 := w.execCLI(nil, "run", "--task", task1Path)
			var permErr error
			if inv := checkEventStreamInvariants(r1); inv != nil {
				permErr = inv
			} else if r1.exit != 0 {
				permErr = fmt.Errorf("round 1 exit=%d stderr=%s", r1.exit, r1.stderr)
			} else {
				dInfo, derr := os.Stat(sessDir)
				fInfo, ferr := os.Stat(filepath.Join(sessDir, "session.json"))
				if derr != nil || ferr != nil {
					permErr = fmt.Errorf("stat dir=%v file=%v", derr, ferr)
				} else if dInfo.Mode().Perm() != 0o700 || fInfo.Mode().Perm() != 0o600 {
					permErr = fmt.Errorf("perms dir=%o file=%o want 700/600", dInfo.Mode().Perm(), fInfo.Mode().Perm())
				}
			}
			w.record("cli4-perms", permErr)

			sid1, _ := findEvent(r1.events, api.EventSessionStarted)["session_id"].(string)
			r2 := w.execCLI(mustJSON(w.baseTask(map[string]any{
				"prompt":  "follow-up feedback token",
				"session": map[string]any{"dir": sessDir, "resume": true},
			})), "run", "--task", "-")
			var resumeErr error
			if inv := checkEventStreamInvariants(r2); inv != nil {
				resumeErr = inv
			} else if r2.exit != 0 {
				resumeErr = fmt.Errorf("round 2 exit=%d stderr=%s", r2.exit, r2.stderr)
			} else {
				st2 := findEvent(r2.events, api.EventSessionStarted)
				bodies := w.fake.lastBodies()
				lastRaw, _ := json.Marshal(bodies[len(bodies)-1])
				if st2 == nil || st2["resumed"] != true || st2["session_id"] != sid1 {
					resumeErr = fmt.Errorf("bad resumed session.started: %v want sid=%s", st2, sid1)
				} else if !strings.Contains(string(lastRaw), "follow-up feedback token") || !strings.Contains(string(lastRaw), "complete the task") {
					resumeErr = errors.New("resumed request missing prior prompt or feedback prompt")
				}
			}
			w.record("cli4-resume", resumeErr)

			savedBefore, _ := os.ReadFile(filepath.Join(sessDir, "session.json"))
			oversizedDir := filepath.Join(w.tmp, "sess-big")
			_ = os.MkdirAll(oversizedDir, 0o700)
			bigFile, _ := os.OpenFile(filepath.Join(oversizedDir, "session.json"), os.O_CREATE|os.O_WRONLY, 0o600)
			_, _ = bigFile.Write(savedBefore)
			_ = bigFile.Truncate(64<<20 + 1)
			_ = bigFile.Close()

			beforeCount := w.fake.requestCount()
			mismatchCases := []struct {
				name string
				over map[string]any
			}{
				{"missing", map[string]any{"session": map[string]any{"dir": filepath.Join(w.tmp, "missing-dir"), "resume": true}}},
				{"oversized", map[string]any{"session": map[string]any{"dir": oversizedDir, "resume": true}}},
				{"role-mismatch", map[string]any{"role": map[string]any{"provider": "chatgpt", "model": "other-model", "effort": "medium", "base_url": ""}, "session": map[string]any{"dir": sessDir, "resume": true}}},
				{"instructions-mismatch", map[string]any{"instructions": "different instructions", "session": map[string]any{"dir": sessDir, "resume": true}}},
				{"tools-mismatch", map[string]any{"tools": []any{"read_file"}, "session": map[string]any{"dir": sessDir, "resume": true}}},
			}
			var misErr error
			for _, tc := range mismatchCases {
				r := w.execCLI(mustJSON(w.baseTask(tc.over)), "run", "--task", "-")
				if inv := checkEventStreamInvariants(r); inv != nil {
					misErr = fmt.Errorf("%s: %v", tc.name, inv)
					break
				}
				ev := findEvent(r.events, api.EventError)
				if r.exit != api.ExitInvalid || ev == nil || ev["class"] != api.ErrClassLoop || ev["reason"] != api.ErrSessionMismatch {
					misErr = fmt.Errorf("%s: exit=%d err=%v", tc.name, r.exit, ev)
					break
				}
			}
			if w.fake.requestCount() != beforeCount {
				misErr = fmt.Errorf("mismatch refusals sent %d requests", w.fake.requestCount()-beforeCount)
			}
			w.record("cli4-mismatch", misErr)

			w.fake.setScript([]fakeExchange{{status: 400}})
			rFail := w.execCLI(mustJSON(w.baseTask(map[string]any{
				"prompt":  "will fail",
				"session": map[string]any{"dir": sessDir, "resume": true},
			})), "run", "--task", "-")
			savedAfter, _ := os.ReadFile(filepath.Join(sessDir, "session.json"))
			var intactErr error
			if inv := checkEventStreamInvariants(rFail); inv != nil {
				intactErr = inv
			} else if rFail.exit != api.ExitFailed {
				intactErr = fmt.Errorf("failed round exit=%d want 1", rFail.exit)
			} else if !bytes.Equal(savedBefore, savedAfter) {
				intactErr = errors.New("session.json changed on failed round")
			}
			w.record("cli4-intact", intactErr)
		}),
		step(`the session directory is 0700 and session.json is 0600`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli4-perms")
		}),
		step(`the resumed round keeps the same session_id with resumed true and sends the feedback prompt`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli4-resume")
		}),
		step(`missing, oversized, role-mismatched, instructions-mismatched, and tool-mismatched resumes fail with loop/session_mismatch exit 2 and zero provider requests`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli4-mismatch")
		}),
		step(`a failed round exits 1 without altering the prior session.json bytes`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli4-intact")
		}),

		step(`I run a task with deadline_seconds 1`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			r := w.execCLI(mustJSON(w.baseTask(map[string]any{"deadline_seconds": 1})), "run", "--task", "-")
			var err error
			if inv := checkEventStreamInvariants(r); inv != nil {
				err = inv
			} else {
				ev := findEvent(r.events, api.EventError)
				end := r.events[len(r.events)-1]
				if r.exit != api.ExitFailed || ev == nil || ev["class"] != api.ErrClassLoop || ev["reason"] != api.ErrDeadline || end["status"] != api.StatusFailed {
					err = fmt.Errorf("exit=%d err=%v end=%v", r.exit, ev, end)
				}
			}
			w.record("cli5-deadline", err)
		}),
		step(`the CLI exits 1 with loop/deadline and session.ended status failed`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli5-deadline")
		}),

		step(`I interrupt a running shell child with SIGINT`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			pidFile := filepath.Join(w.root, "child.pid")
			w.fake.setScript([]fakeExchange{
				{items: []map[string]any{fnCall("s1", "shell", map[string]any{
					"command": fmt.Sprintf("sleep 30 & p=$!; echo $p > %s.tmp && mv %s.tmp %s; wait", pidFile, pidFile, pidFile),
				})}},
			})
			cmd := exec.Command(specBinPath, "run", "--task", "-")
			cmd.Dir = w.root
			cmd.Env = w.env()
			cmd.Stdin = bytes.NewReader(mustJSON(w.baseTask(nil)))
			var outBuf, errBuf bytes.Buffer
			cmd.Stdout = &outBuf
			cmd.Stderr = &errBuf
			if err := cmd.Start(); err != nil {
				w.record("cli5-sigint", err)
				return
			}
			var waitErr error
			done := make(chan struct{})
			go func() {
				waitErr = cmd.Wait()
				close(done)
			}()
			t.Cleanup(func() {
				select {
				case <-done:
				default:
					_ = cmd.Process.Kill()
					<-done
				}
			})
			childPID := 0
			deadline := time.Now().Add(20 * time.Second)
			for time.Now().Before(deadline) {
				if data, err := os.ReadFile(pidFile); err == nil {
					if n, perr := strconv.Atoi(strings.TrimSpace(string(data))); perr == nil && n > 0 {
						childPID = n
						break
					}
				}
				time.Sleep(15 * time.Millisecond)
			}
			if childPID == 0 {
				w.record("cli5-sigint", errors.New("child pid file never appeared"))
				return
			}
			_ = cmd.Process.Signal(syscall.SIGINT)
			select {
			case <-done:
			case <-time.After(25 * time.Second):
				w.record("cli5-sigint", errors.New("CLI did not exit after SIGINT"))
				return
			}
			exitCode := 0
			var ee *exec.ExitError
			if errors.As(waitErr, &ee) {
				exitCode = ee.ExitCode()
			}
			res := cliRunResult{exit: exitCode, stdout: outBuf.String(), stderr: errBuf.String()}
			sc := bufio.NewScanner(strings.NewReader(res.stdout))
			for sc.Scan() {
				var ev map[string]any
				if json.Unmarshal(sc.Bytes(), &ev) == nil {
					res.events = append(res.events, ev)
				}
			}
			var err error
			if inv := checkEventStreamInvariants(res); inv != nil {
				err = inv
			} else if res.exit != api.ExitInterrupted {
				err = fmt.Errorf("exit=%d want 130", res.exit)
			} else if res.events[len(res.events)-1]["status"] != api.StatusInterrupted {
				err = fmt.Errorf("status=%v want interrupted", res.events[len(res.events)-1]["status"])
			} else if !pidGone(childPID, 15*time.Second) {
				_ = syscall.Kill(childPID, syscall.SIGKILL)
				err = fmt.Errorf("child pid %d survived SIGINT", childPID)
			}
			w.record("cli5-sigint", err)
		}),
		step(`the CLI exits 130 with session.ended status interrupted and the child process is gone`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "cli5-sigint")
		}),

		step(`I exercise nil goals, stripped finish/stuck definitions, unsolicited finish, mixed terminal batches, HandleCall, and hook errors`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.signInChatGPT()
			rqCalls := 0
			panicReq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				rqCalls++
				return &provider.Response{}, r.Input, nil
			})
			var nilErr error
			if _, err := (&loop.GoalLoop{Requester: panicReq}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "hi"}}); err == nil {
				nilErr = errors.New("GoalLoop.Run accepted nil Goal")
			}
			if _, err := (&loop.GoalLoop{Requester: panicReq}).Resume(context.Background()); err == nil {
				nilErr = errors.New("GoalLoop.Resume accepted nil Goal")
			}
			nilSrv := newFakeResponsesServer(t, []fakeExchange{{id: "never", items: []map[string]any{msgItem("never")}}})
			nilSys := w.providerSession(nilSrv.srv.URL)
			sess, err := loop.NewSession(loop.SessionConfig{
				Root: w.root, Role: provider.Role{Provider: "chatgpt", Model: "m"},
				Session: nilSys, Client: provider.NewClient("spec"),
			})
			if err != nil {
				nilErr = err
			} else if _, err := sess.Round(context.Background(), "hi", nil); err == nil {
				nilErr = errors.New("Session.Round accepted nil Goal")
			} else if se, ok := sys.AsError(err); ok && se.Class == "provider" {
				nilErr = fmt.Errorf("Session.Round nil Goal reached provider error: %v", err)
			}
			if rqCalls != 0 || nilSrv.requestCount() != 0 {
				nilErr = fmt.Errorf("nil goal dispatched requests: rq=%d srv=%d", rqCalls, nilSrv.requestCount())
			}
			w.record("loop1-nil", nilErr)

			var seenDefs []any
			turnNo := 0
			tl := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Enabled: []string{tools.ReadFileTool, tools.WriteFileTool}}
			readDef, _ := tools.Definition(tools.ReadFileTool)
			defs := []any{readDef, loop.TerminalDefinition("finish"), loop.TerminalDefinition("stuck")}
			rq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				turnNo++
				if turnNo == 1 {
					seenDefs = r.Tools
					return &provider.Response{Items: []map[string]any{fnCall("f1", "finish", map[string]any{"summary": "early"})}}, r.Input, nil
				}
				if turnNo == 2 {
					return &provider.Response{Items: []map[string]any{msgItem("no tools")}}, r.Input, nil
				}
				return &provider.Response{Items: []map[string]any{fnCall("w1", "write_file", map[string]any{"path": "ok.txt", "content": "ok"})}}, r.Input, nil
			})
			gl := &loop.GoalLoop{
				Round:     loop.Round{Owner: "spec", Tools: tl, Definitions: defs},
				Requester: rq,
				Goal: func(ctx context.Context) ([]string, error) {
					if _, err := os.Stat(filepath.Join(w.root, "ok.txt")); err == nil {
						return nil, nil
					}
					return []string{"ok.txt missing"}, nil
				},
			}
			gr, gerr := gl.Run(context.Background(), []any{map[string]any{"role": "user", "content": "start"}})
			var stripErr error
			if gerr != nil || gr.Outcome != loop.GoalReached || gr.Turns != 3 {
				stripErr = fmt.Errorf("gr=%+v err=%v", gr, gerr)
			} else {
				for _, d := range seenDefs {
					if m, ok := d.(map[string]any); ok && (m["name"] == "finish" || m["name"] == "stuck") {
						stripErr = fmt.Errorf("GoalLoop sent stripped tool %v", m["name"])
					}
				}
				if len(seenDefs) != 1 {
					stripErr = fmt.Errorf("expected 1 kept definition, got %d", len(seenDefs))
				}
			}
			w.record("loop1-strip", stripErr)

			bigOut := strings.Repeat("Z", 20000)
			mixedReq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				return &provider.Response{Items: []map[string]any{
					fnCall("a1", "write_file", map[string]any{"path": "a.txt", "content": "a"}),
					fnCall("t1", "finish", map[string]any{"summary": "first"}),
					fnCall("b1", "write_file", map[string]any{"path": "b.txt", "content": "b"}),
					fnCall("t2", "finish", map[string]any{"summary": "second"}),
				}}, r.Input, nil
			})
			mixRes, mixErr := (&loop.GoalLoop{
				Round:     loop.Round{Owner: "spec", Tools: tl},
				Requester: mixedReq,
				Hooks: loop.Hooks{
					HandleCall: func(ctx context.Context, call tools.Call) (loop.Handled, error) {
						if call.CallID() == "a1" {
							return loop.Handled{Handled: true, Output: tools.Output{Text: bigOut}}, nil
						}
						return loop.Handled{}, nil
					},
				},
				Goal: func(ctx context.Context) ([]string, error) { return nil, nil },
			}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "mix"}})
			var batchErr, hookErr error
			if mixErr != nil {
				batchErr, hookErr = mixErr, mixErr
			} else if data, err := os.ReadFile(filepath.Join(w.root, "b.txt")); err != nil || string(data) != "b" {
				batchErr = fmt.Errorf("b.txt after terminal call not written: err=%v data=%q", err, data)
			} else {
				outs := map[any]string{}
				for _, it := range mixRes.Input {
					m, _ := it.(map[string]any)
					if m["type"] == "function_call_output" {
						outs[m["call_id"]], _ = m["output"].(string)
					}
				}
				if _, hasT1 := outs["t1"]; hasT1 {
					batchErr = errors.New("terminal call t1 produced function_call_output")
				} else if _, hasT2 := outs["t2"]; hasT2 {
					batchErr = errors.New("terminal call t2 produced function_call_output")
				}
				if len(outs["a1"]) != len(bigOut) {
					hookErr = fmt.Errorf("HandleCall output cut to %d want %d", len(outs["a1"]), len(bigOut))
				}
			}
			fsrv := newFakeResponsesServer(t, []fakeExchange{{items: []map[string]any{
				fnCall("t1", "finish", map[string]any{"summary": "first"}),
				fnCall("b2", "write_file", map[string]any{"path": "c.txt", "content": "c"}),
				fnCall("t2", "finish", map[string]any{"summary": "second"}),
			}}})
			sSys := w.providerSession(fsrv.srv.URL)
			s2, _ := loop.NewSession(loop.SessionConfig{
				Root: w.root, Role: provider.Role{Provider: "chatgpt", Model: "m"}, Session: sSys, Client: provider.NewClient("spec"),
			})
			sRes, sErr := s2.Round(context.Background(), "batch", func(ctx context.Context) ([]string, error) { return nil, nil })
			if batchErr == nil && (sErr != nil || sRes.Terminal == nil || sRes.Terminal.CallID() != "t2") {
				batchErr = fmt.Errorf("last terminal call mismatch: res=%+v err=%v", sRes.Terminal, sErr)
			}
			w.record("loop1-batch", batchErr)

			sentinel := errors.New("hook stop sentinel")
			hookReq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				return &provider.Response{Items: []map[string]any{
					fnCall("hb1", "write_file", map[string]any{"path": "hook-blocked.txt", "content": "nope"}),
				}}, r.Input, nil
			})
			fail := func() error { return sentinel }
			for name, hooks := range map[string]loop.Hooks{
				"BeforeRequest": {BeforeRequest: func(context.Context, []any) error { return fail() }},
				"AfterResponse": {AfterResponse: func(context.Context, *provider.Response, []any) error { return fail() }},
				"BeforeCall":    {BeforeCall: func(context.Context, tools.Call, []any) error { return fail() }},
				"HandleCall":    {HandleCall: func(context.Context, tools.Call) (loop.Handled, error) { return loop.Handled{}, fail() }},
				"AfterCall":     {AfterCall: func(context.Context, tools.Call, tools.Output, bool, []any) error { return fail() }},
			} {
				_, hErr := (&loop.GoalLoop{
					Round:     loop.Round{Owner: "spec", Tools: tl},
					Requester: hookReq,
					Hooks:     hooks,
					Goal:      func(ctx context.Context) ([]string, error) { return nil, nil },
				}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "hook"}})
				if hookErr == nil && hErr != sentinel {
					hookErr = fmt.Errorf("%s: got %v want the sentinel unchanged", name, hErr)
				}
				if name != "AfterCall" && hookErr == nil {
					if _, err := os.Stat(filepath.Join(w.root, "hook-blocked.txt")); !os.IsNotExist(err) {
						hookErr = fmt.Errorf("%s: hook error did not stop before tool execution", name)
					}
				}
				_ = os.Remove(filepath.Join(w.root, "hook-blocked.txt"))
			}
			w.record("loop1-hook", hookErr)
		}),
		step(`nil goals are refused before any request in GoalLoop.Run, GoalLoop.Resume, and Session.Round`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop1-nil")
		}),
		step(`finish and stuck are stripped from GoalLoop definitions and cannot bypass an unmet goal`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop1-strip")
		}),
		step(`a mixed batch executes calls after a terminal call, records the last terminal call, and omits terminal outputs`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop1-batch")
		}),
		step(`HandleCall outputs pass uncut and a hook error stops the round unchanged`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop1-hook")
		}),

		step(`I drive GoalLoop through read turns, progress reset, repeated no-op edits, consecutive inactive turns, and already-met Resume`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			_ = os.WriteFile(filepath.Join(w.root, "f.txt"), []byte("v0"), 0o644)
			tl := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Enabled: []string{tools.ReadFileTool, tools.WriteFileTool, tools.ReplaceTextTool}}
			stepNo := 0
			treeState := "t0"
			unmet := []string{"item-1", "item-2", "item-3"}
			var seenModels []string
			var freshInputText string
			var turn13Fresh, turn17Continued bool
			stronger := provider.Role{Provider: "chatgpt", Model: "strong-model", Effort: "high"}
			rq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				stepNo++
				if stepNo > 30 {
					return nil, r.Input, errors.New("stall loop exceeded turn bound")
				}
				seenModels = append(seenModels, r.Role.Model)
				if stepNo == 12 && len(r.Input) == 1 {
					m, _ := r.Input[0].(map[string]any)
					freshInputText, _ = m["content"].(string)
				}
				if stepNo == 13 && len(r.Input) == 1 {
					turn13Fresh = true
				}
				if stepNo == 17 && len(r.Input) > 1 {
					turn17Continued = true
				}
				switch {
				case stepNo <= 6:
					return &provider.Response{Items: []map[string]any{fnCall(fmt.Sprintf("r%d", stepNo), "read_file", map[string]any{"path": "f.txt"})}}, r.Input, nil
				case stepNo == 7:
					return &provider.Response{Items: []map[string]any{fnCall("w7", "write_file", map[string]any{"path": "f.txt", "content": "v0"})}}, r.Input, nil
				case stepNo == 8:
					treeState = "t1"
					unmet = []string{"item-1", "item-2"}
					return &provider.Response{Items: []map[string]any{fnCall("w8", "write_file", map[string]any{"path": "f.txt", "content": "v1"})}}, r.Input, nil
				case stepNo == 9:
					treeState = "t2"
					return &provider.Response{Items: []map[string]any{fnCall("e9", "replace_text", map[string]any{"path": "f.txt", "old_text": "v1", "new_text": "v2"})}}, r.Input, nil
				case stepNo == 10:
					treeState = "t1"
					return &provider.Response{Items: []map[string]any{fnCall("e10", "replace_text", map[string]any{"path": "f.txt", "old_text": "v2", "new_text": "v1"})}}, r.Input, nil
				case stepNo == 11:
					treeState = "t2"
					return &provider.Response{Items: []map[string]any{fnCall("e11", "replace_text", map[string]any{"path": "f.txt", "old_text": "v1", "new_text": "v2"})}}, r.Input, nil
				case stepNo == 12:
					return &provider.Response{Items: []map[string]any{fnCall("w12", "write_file", map[string]any{"path": "f.txt", "content": "v2"})}}, r.Input, nil
				case stepNo == 13:
					treeState = "t3"
					unmet = []string{"item-1"}
					return &provider.Response{Items: []map[string]any{fnCall("w13", "write_file", map[string]any{"path": "f.txt", "content": "v3"})}}, r.Input, nil
				default:
					return &provider.Response{Items: []map[string]any{fnCall(fmt.Sprintf("w%d", stepNo), "write_file", map[string]any{"path": "f.txt", "content": "v3"})}}, r.Input, nil
				}
			})
			gr, err := (&loop.GoalLoop{
				Round:     loop.Round{Owner: "spec", Role: provider.Role{Provider: "chatgpt", Model: "base-model"}, Tools: tl},
				Requester: rq,
				Goal:      func(ctx context.Context) ([]string, error) { return slices.Clone(unmet), nil },
				Tree:      func(ctx context.Context) (string, error) { return treeState, nil },
				Diff:      func(ctx context.Context) (string, error) { return "diff-marker", nil },
				Intent:    "intent-marker",
				Stronger:  &stronger,
			}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "go"}})
			var readResetErr, stallErr error
			if err != nil {
				readResetErr, stallErr = err, err
			} else {
				if gr.Turns != 17 {
					readResetErr = fmt.Errorf("turns=%d want 17 (reads and progress reset must keep full stall budget)", gr.Turns)
				}
				modelsOK := len(seenModels) == 17
				for i := 0; modelsOK && i < 12; i++ {
					if seenModels[i] != "base-model" {
						modelsOK = false
					}
				}
				for i := 12; modelsOK && i < 17; i++ {
					if seenModels[i] != "strong-model" {
						modelsOK = false
					}
				}
				if gr.Outcome != loop.GoalUnchanged || gr.Conversations != 4 || !slices.Equal(gr.Unmet, []string{"item-1"}) {
					stallErr = fmt.Errorf("unexpected stall result: %+v", gr)
				} else if !strings.Contains(freshInputText, "intent-marker") || !strings.Contains(freshInputText, "diff-marker") || !strings.Contains(freshInputText, "item-1") || !strings.Contains(freshInputText, "item-2") {
					stallErr = fmt.Errorf("fresh conversation missing intent/diff/unmet: %q", freshInputText)
				} else if !modelsOK || !turn13Fresh || !turn17Continued {
					stallErr = fmt.Errorf("stronger single-switch mismatch: models=%v turn13Fresh=%v turn17Cont=%v", seenModels, turn13Fresh, turn17Continued)
				}
			}
			w.record("loop2-reads", readResetErr)
			w.record("loop2-stall", stallErr)

			inactTurn := 0
			inactTree := "it0"
			inactUnmet := []string{"red-1", "red-2"}
			var nudgeSeen, badNudge, recoveryFresh bool
			const nudgePrompt = "Use a tool to investigate or repair the failure."
			inactReq := funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
				inactTurn++
				if inactTurn > 20 {
					return nil, r.Input, errors.New("inactivity loop exceeded turn bound")
				}
				raw, _ := json.Marshal(r.Input)
				hasNudge := strings.Contains(string(raw), nudgePrompt)
				if (inactTurn == 3 || inactTurn == 4) && hasNudge {
					badNudge = true
				}
				if inactTurn == 5 && hasNudge {
					nudgeSeen = true
				}
				if inactTurn == 6 && len(r.Input) == 1 {
					if m, ok := r.Input[0].(map[string]any); ok {
						txt, _ := m["content"].(string)
						if strings.Contains(txt, "inact-intent") && strings.Contains(txt, "inact-diff") {
							recoveryFresh = true
						}
					}
				}
				switch inactTurn {
				case 2:
					inactTree = "it1"
				case 3:
					inactUnmet = []string{"red-1"}
				case 6:
					return &provider.Response{Items: []map[string]any{fnCall("rd6", "read_file", map[string]any{"path": "f.txt"})}}, r.Input, nil
				}
				return &provider.Response{Items: []map[string]any{msgItem("thinking")}}, r.Input, nil
			})
			ir, ierr := (&loop.GoalLoop{
				Round:     loop.Round{Owner: "spec", Tools: tl},
				Requester: inactReq,
				Goal:      func(ctx context.Context) ([]string, error) { return slices.Clone(inactUnmet), nil },
				Tree:      func(ctx context.Context) (string, error) { return inactTree, nil },
				Intent:    "inact-intent",
				Diff:      func(ctx context.Context) (string, error) { return "inact-diff", nil },
			}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "start"}})
			var inactErr error
			if ierr != nil || badNudge || !nudgeSeen || !recoveryFresh || ir.Outcome != loop.GoalUnchanged || ir.Conversations != 2 || ir.Turns != 8 {
				inactErr = fmt.Errorf("inactivity recovery mismatch: badNudge=%v nudge=%v fresh=%v res=%+v err=%v", badNudge, nudgeSeen, recoveryFresh, ir, ierr)
			}
			w.record("loop2-inact", inactErr)

			resCalls := 0
			rr, rerr := (&loop.GoalLoop{
				Requester: funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
					resCalls++
					return &provider.Response{}, r.Input, nil
				}),
				Goal: func(ctx context.Context) ([]string, error) { return nil, nil },
			}).Resume(context.Background())
			if rerr != nil || rr.Outcome != loop.GoalReached || rr.Turns != 0 || resCalls != 0 {
				w.record("loop2-resume", fmt.Errorf("resume mismatch: res=%+v calls=%d err=%v", rr, resCalls, rerr))
			} else {
				w.record("loop2-resume", nil)
			}
		}),
		step(`reads never advance the stall counter and progress resets it`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop2-reads")
		}),
		step(`revisiting a known tree and unmet list triggers fresh conversation on stall 2, Stronger once on stall 3, and GoalUnchanged on stall 4`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop2-stall")
		}),
		step(`consecutive inactive turns nudge once, trigger exactly one fresh recovery conversation, and then stop with GoalUnchanged`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop2-inact")
		}),
		step(`GoalLoop.Resume returns GoalReached with zero turns when the goal is already met`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop2-resume")
		}),

		step(`I run unhooked concurrent list_files, conflicting write-then-read, barrier shell calls, and failing or cancelled streamed attempts`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			_ = os.MkdirAll(filepath.Join(w.root, "d1"), 0o755)
			_ = os.MkdirAll(filepath.Join(w.root, "d2"), 0o755)
			entered1 := make(chan struct{})
			entered2 := make(chan struct{})
			release1 := make(chan struct{})
			var overlapErr error
			repo := &funcGit{fn: func(args ...string) (tools.GitResult, error) {
				last := args[len(args)-1]
				if last == "d1" {
					close(entered1)
					select {
					case <-entered2:
					case <-time.After(20 * time.Second):
						return tools.GitResult{}, errors.New("d1 timed out waiting for concurrent d2")
					}
					<-release1
					return tools.GitResult{Stdout: "d1/first.txt\x00"}, nil
				}
				if last == "d2" {
					<-entered1
					close(entered2)
					defer close(release1)
					return tools.GitResult{Stdout: "d2/second.txt\x00"}, nil
				}
				return tools.GitResult{Stdout: "ok.txt\x00"}, nil
			}}
			tl := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Repo: repo, Enabled: []string{tools.ListFilesTool, tools.ReadFileTool, tools.WriteFileTool, tools.ShellTool}}
			gr, err := (&loop.GoalLoop{
				Round: loop.Round{Owner: "spec", Tools: tl},
				Requester: funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
					return &provider.Response{Items: []map[string]any{
						fnCall("l1", "list_files", map[string]any{"path": "d1"}),
						fnCall("l2", "list_files", map[string]any{"path": "d2"}),
					}}, r.Input, nil
				}),
				Goal: func(ctx context.Context) ([]string, error) { return nil, nil },
			}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "overlap"}})
			if err != nil {
				overlapErr = err
			} else {
				var order []string
				for _, it := range gr.Input {
					m, _ := it.(map[string]any)
					if m["type"] == "function_call_output" {
						order = append(order, fmt.Sprintf("%v=%v", m["call_id"], m["output"]))
					}
				}
				if !slices.Equal(order, []string{"l1=d1/first.txt", "l2=d2/second.txt"}) {
					overlapErr = fmt.Errorf("unexpected output order: %v", order)
				}
			}
			w.record("loop3-overlap", overlapErr)

			var serialErr error
			_ = os.WriteFile(filepath.Join(w.root, "target.txt"), []byte("initial\n"), 0o644)
			pad := strings.Repeat("x", 100000)
			sFlag := false
			barrierRepo := &funcGit{fn: func(args ...string) (tools.GitResult, error) {
				if _, err := os.Stat(filepath.Join(w.root, "shell-ran")); err == nil {
					sFlag = true
				}
				return tools.GitResult{Stdout: "shell-ran\x00"}, nil
			}}
			tl2 := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Repo: barrierRepo, Enabled: []string{tools.ListFilesTool, tools.ReadFileTool, tools.WriteFileTool, tools.ShellTool}}
			gr2, err := (&loop.GoalLoop{
				Round: loop.Round{Owner: "spec", Tools: tl2},
				Requester: funcRequester(func(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
					return &provider.Response{Items: []map[string]any{
						fnCall("w1", "write_file", map[string]any{"path": "target.txt", "content": "v1\n" + pad}),
						fnCall("r1", "read_file", map[string]any{"path": "target.txt", "start_line": 1, "end_line": 1}),
						fnCall("w2", "write_file", map[string]any{"path": "target.txt", "content": "v2\n" + pad}),
						fnCall("r2", "read_file", map[string]any{"path": "target.txt", "start_line": 1, "end_line": 1}),
						fnCall("w3", "write_file", map[string]any{"path": "target.txt", "content": "v3\n" + pad}),
						fnCall("r3", "read_file", map[string]any{"path": "target.txt", "start_line": 1, "end_line": 1}),
						fnCall("w4", "write_file", map[string]any{"path": "target.txt", "content": "v4\n" + pad}),
						fnCall("r4", "read_file", map[string]any{"path": "target.txt", "start_line": 1, "end_line": 1}),
						fnCall("sh1", "shell", map[string]any{"command": "sleep 0.03; echo ok > shell-ran"}),
						fnCall("ls1", "list_files", map[string]any{}),
					}}, r.Input, nil
				}),
				Goal: func(ctx context.Context) ([]string, error) { return nil, nil },
			}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "serial"}})
			if err != nil {
				serialErr = err
			} else {
				reads := map[string]string{}
				for _, it := range gr2.Input {
					m, _ := it.(map[string]any)
					if m["type"] == "function_call_output" {
						id, _ := m["call_id"].(string)
						reads[id], _ = m["output"].(string)
					}
				}
				if reads["r1"] != "1\tv1" || reads["r2"] != "1\tv2" || reads["r3"] != "1\tv3" || reads["r4"] != "1\tv4" || !sFlag {
					serialErr = fmt.Errorf("serialization failed: reads=%v shellBeforeList=%v", reads, sFlag)
				}
			}
			w.record("loop3-serial", serialErr)

			w.signInChatGPT()
			pidFile := filepath.Join(w.root, "early.pid")
			pipeFile := filepath.Join(w.root, "early.pipe")
			pipe, pipeErr := openHolderPipe(pipeFile)
			if pipeErr != nil {
				t.Fatal(pipeErr)
			}
			defer syscall.Close(pipe)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			earlySrv := newFakeResponsesServer(t, []fakeExchange{{
				handler: func(rw http.ResponseWriter, r *http.Request, _ map[string]any) {
					rw.Header().Set("Content-Type", "text/event-stream")
					fl, _ := rw.(http.Flusher)
					item := fnCall("es1", "shell", map[string]any{
						"command": fmt.Sprintf("exec 9>%s; trap 'sleep 0.5; : > %s.term; exit 0' TERM; sleep 30 & p=$!; echo $p > %s.tmp && mv %s.tmp %s; wait", pipeFile, pidFile, pidFile, pidFile, pidFile),
					})
					b, _ := json.Marshal(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": item})
					fmt.Fprintf(rw, "data: %s\n\n", b)
					if fl != nil {
						fl.Flush()
					}
					<-r.Context().Done()
				},
			}})
			go func() {
				dl := time.Now().Add(20 * time.Second)
				for time.Now().Before(dl) {
					if _, err := os.Stat(pidFile); err == nil {
						cancel()
						return
					}
					time.Sleep(10 * time.Millisecond)
				}
				cancel()
			}()
			sSys := w.providerSession(earlySrv.srv.URL)
			direct := &loop.Direct{Client: provider.NewClient("spec"), Session: sSys}
			tl3 := &tools.Tools{Root: w.root, Session: sSys, Enabled: []string{tools.ShellTool}}
			earlyRes, earlyErr := (&loop.GoalLoop{
				Round:     loop.Round{Owner: "spec", Role: provider.Role{Provider: "chatgpt", Model: "m"}, Tools: tl3},
				Requester: direct,
				Goal:      func(ctx context.Context) ([]string, error) { return nil, nil },
			}).Run(ctx, []any{map[string]any{"role": "user", "content": "abort"}})
			heldAfterCancel := pipeHeld(pipe)
			_, termErr := os.Stat(pidFile + ".term")
			var abortErr error
			if !errors.Is(earlyErr, context.Canceled) {
				abortErr = fmt.Errorf("expected context.Canceled, got %v", earlyErr)
			} else if len(earlyRes.Input) != 0 {
				abortErr = fmt.Errorf("cancelled attempt published %d items", len(earlyRes.Input))
			} else if _, err := os.Stat(pidFile); err != nil {
				abortErr = fmt.Errorf("early shell never started: %v", err)
			} else if heldAfterCancel || termErr != nil {
				abortErr = errors.New("early shell was not cancelled and joined")
			}

			if abortErr == nil {
				failPidFile := filepath.Join(w.root, "fail-early.pid")
				failPipeFile := filepath.Join(w.root, "fail-early.pipe")
				failPipe, failPipeErr := openHolderPipe(failPipeFile)
				if failPipeErr != nil {
					t.Fatal(failPipeErr)
				}
				defer syscall.Close(failPipe)
				aliveOnRetry := false
				failSrv := newFakeResponsesServer(t, []fakeExchange{
					{
						handler: func(rw http.ResponseWriter, r *http.Request, _ map[string]any) {
							rw.Header().Set("Content-Type", "text/event-stream")
							fl, _ := rw.(http.Flusher)
							item := fnCall("es2", "shell", map[string]any{
								"command": fmt.Sprintf("exec 9>%s; trap 'sleep 0.5; : > %s.term; exit 0' TERM; sleep 30 & p=$!; echo $p > %s.tmp && mv %s.tmp %s; wait", failPipeFile, failPidFile, failPidFile, failPidFile, failPidFile),
							})
							b, _ := json.Marshal(map[string]any{"type": "response.output_item.done", "output_index": 0, "item": item})
							fmt.Fprintf(rw, "data: %s\n\n", b)
							if fl != nil {
								fl.Flush()
							}
							dl := time.Now().Add(20 * time.Second)
							for time.Now().Before(dl) {
								if _, err := os.Stat(failPidFile); err == nil {
									break
								}
								time.Sleep(10 * time.Millisecond)
							}
						},
					},
					{
						handler: func(rw http.ResponseWriter, r *http.Request, _ map[string]any) {
							_, termErr := os.Stat(failPidFile + ".term")
							aliveOnRetry = pipeHeld(failPipe) || termErr != nil
							rw.Header().Set("Content-Type", "text/event-stream")
							fmt.Fprint(rw, "data: {\"type\":\"response.failed\",\"response\":{\"error\":{\"code\":\"invalid_request_error\",\"message\":\"stream failed\"}}}\n\n")
						},
					},
				})
				sFailSys := w.providerSession(failSrv.srv.URL)
				failClient := provider.NewClient("spec")
				failClient.Sleep = func(context.Context, time.Duration) error { return nil }
				directFail := &loop.Direct{Client: failClient, Session: sFailSys}
				tl4 := &tools.Tools{Root: w.root, Session: sFailSys, Enabled: []string{tools.ShellTool}}
				failRes, failErr := (&loop.GoalLoop{
					Round:     loop.Round{Owner: "spec", Role: provider.Role{Provider: "chatgpt", Model: "m"}, Tools: tl4},
					Requester: directFail,
					Goal:      func(ctx context.Context) ([]string, error) { return nil, nil },
				}).Run(context.Background(), []any{map[string]any{"role": "user", "content": "fail-abort"}})
				heldAfterFailure := pipeHeld(failPipe)
				if failErr == nil {
					abortErr = errors.New("failed stream attempt unexpectedly succeeded")
				} else if aliveOnRetry {
					abortErr = errors.New("early shell from failed attempt was still running on retry")
				} else if len(failRes.Input) != 0 {
					abortErr = fmt.Errorf("failed attempt published %d items", len(failRes.Input))
				} else if _, err := os.Stat(failPidFile); err != nil {
					abortErr = fmt.Errorf("failed-attempt early shell never started: %v", err)
				} else if heldAfterFailure {
					abortErr = errors.New("failed-attempt early shell survived")
				}
			}
			w.record("loop3-abort", abortErr)
		}),
		step(`non-conflicting list_files calls overlap concurrently and return outputs in original call order`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop3-overlap")
		}),
		step(`conflicting writes and shell barriers serialize in call order`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop3-serial")
		}),
		step(`failing or cancelled attempts cancel and join early-started calls without publishing partial output`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop3-abort")
		}),

		step(`I run condensation, failed condensation, model context overflow, irreducible over-target input, and usage accounting`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.signInChatGPT()
			prof := firstProfileFor(t, "chatgpt")
			if prof.Limits.Context == nil {
				t.Fatal("chatgpt profile has nil context limit")
			}
			role := provider.Role{Provider: prof.Provider, Model: prof.Model, Effort: "medium"}
			target := provider.UsableInputBytes(prof.Limits)
			ctxLimit := *prof.Limits.Context
			chunkSize := (target / 3) + 15000
			reducibleInput := []any{
				map[string]any{"role": "user", "content": "KEEP-ORIGINAL-TASK"},
				fnCall("e1", "read_file", map[string]any{"path": "a"}),
				tools.OutputItem("e1", strings.Repeat("a", chunkSize)),
				fnCall("e2", "read_file", map[string]any{"path": "b"}),
				tools.OutputItem("e2", strings.Repeat("b", chunkSize)),
				fnCall("e3", "read_file", map[string]any{"path": "c"}),
				tools.OutputItem("e3", strings.Repeat("c", chunkSize)),
				fnCall("e4", "read_file", map[string]any{"path": "d"}),
				tools.OutputItem("e4", "KEEP-NEWEST-EXCHANGE"),
			}

			var obsRecords []map[string]any
			obs := funcObserver(func(rec map[string]any) { obsRecords = append(obsRecords, rec) })
			srv := newFakeResponsesServer(t, []fakeExchange{
				{id: "sum1", items: []map[string]any{msgItem("compact summary 1")}, usage: completeUsage(100, 0, 20, 0)},
				{id: "sum2", items: []map[string]any{msgItem("compact summary 2")}, usage: completeUsage(100, 0, 20, 0)},
				{id: "main1", items: []map[string]any{msgItem("answer")}, usage: completeUsage(50, 0, 10, 0)},
			})
			sSys := w.providerSession(srv.srv.URL)
			var condEvents []loop.Condensation
			direct := &loop.Direct{
				Client: provider.NewClient("spec"), Session: sSys, Observer: obs,
				Condensed: func(c loop.Condensation) { condEvents = append(condEvents, c) },
			}
			_, sent, err := direct.Request(context.Background(), loop.Request{Owner: "spec", Role: role, Instructions: "inst", Input: reducibleInput})
			var condErr error
			if err != nil {
				condErr = err
			} else if len(condEvents) != 1 || condEvents[0].Failed || condEvents[0].Requests < 1 || condEvents[0].CondensedExchanges < 1 || condEvents[0].BytesAfter > target {
				condErr = fmt.Errorf("bad condensation event: %+v", condEvents)
			} else {
				hasCondPurpose := false
				for _, r := range obsRecords {
					if r["purpose"] == "condensation" {
						hasCondPurpose = true
					}
				}
				bodies := srv.lastBodies()
				sumHadTools := false
				for _, sb := range bodies[:len(bodies)-1] {
					if toolsList, _ := sb["tools"].([]any); len(toolsList) != 0 {
						sumHadTools = true
					}
				}
				var hasUser, hasHeader, hasE4Call, hasE4Out bool
				for _, it := range sent {
					m, _ := it.(map[string]any)
					if m["role"] == "user" && m["content"] == "KEEP-ORIGINAL-TASK" {
						hasUser = true
					}
					if c, ok := m["content"].(string); ok && m["role"] == "user" && strings.HasPrefix(c, loop.CondensedHeader) {
						hasHeader = true
					}
					if m["type"] == "function_call" && m["call_id"] == "e4" {
						hasE4Call = true
					}
					if m["type"] == "function_call_output" && m["call_id"] == "e4" && m["output"] == "KEEP-NEWEST-EXCHANGE" {
						hasE4Out = true
					}
				}
				if !hasCondPurpose {
					condErr = errors.New("summarization attempt missing purpose=condensation")
				} else if sumHadTools {
					condErr = errors.New("summarization request carried tools")
				} else if len(tools.Unanswered(sent)) != 0 || !hasUser || !hasHeader || !hasE4Call || !hasE4Out {
					condErr = fmt.Errorf("condensed input broken: unanswered=%v user=%v header=%v e4Call=%v e4Out=%v", tools.Unanswered(sent), hasUser, hasHeader, hasE4Call, hasE4Out)
				}
			}
			w.record("loop4-condense", condErr)

			srvFail := newFakeResponsesServer(t, []fakeExchange{
				{id: "sum-empty", items: []map[string]any{msgItem("")}, usage: completeUsage(80, 0, 0, 0)},
				{id: "main-orig", items: []map[string]any{msgItem("kept original")}, usage: completeUsage(500, 0, 10, 0)},
			})
			sSysFail := w.providerSession(srvFail.srv.URL)
			var failConds []loop.Condensation
			directFail := &loop.Direct{
				Client: provider.NewClient("spec"), Session: sSysFail,
				Condensed: func(c loop.Condensation) { failConds = append(failConds, c) },
			}
			_, sentOrig, ferr := directFail.Request(context.Background(), loop.Request{Owner: "spec", Role: role, Instructions: "inst", Input: reducibleInput})
			var failCondErr error
			if ferr != nil {
				failCondErr = ferr
			} else if len(failConds) != 1 || !failConds[0].Failed || failConds[0].Requests != 1 || failConds[0].CondensedExchanges != 0 || failConds[0].KeptExchanges != 0 || failConds[0].BytesAfter != 0 || failConds[0].SummaryBytes != 0 {
				failCondErr = fmt.Errorf("bad failed condensation: %+v", failConds)
			} else if !bytes.Equal(mustJSON(sentOrig), mustJSON(reducibleInput)) {
				failCondErr = errors.New("failed condensation altered original input")
			}
			w.record("loop4-failcond", failCondErr)

			srvCtx := newFakeResponsesServer(t, []fakeExchange{
				{id: "irred", items: []map[string]any{msgItem("ok")}},
			})
			sSysCtx := w.providerSession(srvCtx.srv.URL)
			directCtx := &loop.Direct{Client: provider.NewClient("spec"), Session: sSysCtx}
			overCtxInput := []any{map[string]any{"role": "user", "content": strings.Repeat("x", ctxLimit+1024)}}
			overBody := directCtx.Client.Body(provider.Request{Role: role, Instructions: "inst", Input: overCtxInput})
			overMeasured, _ := tools.Measure(overBody, role)
			_, _, overErr := directCtx.Request(context.Background(), loop.Request{Owner: "spec", Role: role, Instructions: "inst", Input: overCtxInput})
			var ctxErr error
			if se, ok := sys.AsError(overErr); !ok || se.Class != api.ErrClassLoop || se.Reason != api.ErrContextBudget || !strings.Contains(se.Detail, strconv.Itoa(ctxLimit)) || !strings.Contains(se.Detail, strconv.Itoa(overMeasured.RenderedBytes)) || srvCtx.requestCount() != 0 {
				ctxErr = fmt.Errorf("over-context refusal mismatch: err=%v want rendered=%d limit=%d reqs=%d", overErr, overMeasured.RenderedBytes, ctxLimit, srvCtx.requestCount())
			} else {
				irredPayload := strings.Repeat("y", target+10000)
				irredInput := []any{map[string]any{"role": "user", "content": irredPayload}}
				if _, sentIrred, ierr := directCtx.Request(context.Background(), loop.Request{Owner: "spec", Role: role, Instructions: "inst", Input: irredInput}); ierr != nil || srvCtx.requestCount() != 1 || !strings.Contains(string(mustJSON(sentIrred)), irredPayload) {
					ctxErr = fmt.Errorf("irreducible within-context failed: err=%v reqs=%d", ierr, srvCtx.requestCount())
				}
			}
			w.record("loop4-ctx", ctxErr)

			var usageErr error
			ten, maxInt, one := 10, math.MaxInt, 1
			for _, tc := range []struct {
				name string
				u    api.Usage
			}{
				{"nil", loop.UsageOf(nil)},
				{"missing", loop.UsageOf(&provider.Response{})},
				{"inconsistent", loop.UsageOf(&provider.Response{
					UsageState: provider.UsageInconsistent,
					Known:      provider.KnownUsage{Input: &ten, Cached: &ten, Output: &ten, Reasoning: &ten},
				})},
			} {
				if tc.u.State != api.UsageUnknown || tc.u.Input != nil || tc.u.Cached != nil || tc.u.Output != nil || tc.u.Reasoning != nil {
					usageErr = fmt.Errorf("bad %s usage: %+v", tc.name, tc.u)
					break
				}
			}
			sumEmpty := loop.SumUsage()
			sumPartial := loop.SumUsage(
				api.Usage{Input: &ten, Cached: &ten, Output: &ten, Reasoning: &ten},
				api.Usage{Input: &ten, Cached: nil, Output: &ten, Reasoning: &ten},
			)
			sumOverflow := loop.SumUsage(
				api.Usage{Input: &maxInt, Cached: &ten, Output: &maxInt, Reasoning: &ten},
				api.Usage{Input: &one, Cached: &ten, Output: &one, Reasoning: &ten},
			)
			if usageErr == nil {
				if sumEmpty.State != api.UsageUnknown || sumEmpty.Input != nil || sumEmpty.Cached != nil || sumEmpty.Output != nil || sumEmpty.Reasoning != nil {
					usageErr = fmt.Errorf("bad empty sum: %+v", sumEmpty)
				} else if sumPartial.State != api.UsagePartial || sumPartial.Cached != nil || sumPartial.Input == nil || *sumPartial.Input != 20 || sumPartial.Output == nil || *sumPartial.Output != 20 || sumPartial.Reasoning == nil || *sumPartial.Reasoning != 20 {
					usageErr = fmt.Errorf("bad partial sum: %+v", sumPartial)
				} else if sumOverflow.State != api.UsagePartial || sumOverflow.Input != nil || sumOverflow.Output != nil || sumOverflow.Cached == nil || *sumOverflow.Cached != 20 {
					usageErr = fmt.Errorf("bad overflow sum: %+v", sumOverflow)
				}
			}
			w.record("loop4-usage", usageErr)
		}),
		step(`over-target reducible history condenses with purpose condensation, keeps user messages exact, prepends CondensedHeader, and discloses success`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop4-condense")
		}),
		step(`a failed summarization discloses Failed true once and keeps the original input when it fits context`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop4-failcond")
		}),
		step(`exceeding documented context_tokens fails with loop/context_budget_exceeded naming both sizes while irreducible within-context input sends whole`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop4-ctx")
		}),
		step(`UsageOf and SumUsage preserve unknown, inconsistent, missing, and overflowing categories as nil`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop4-usage")
		}),

		step(`I build workspace snapshots across small, empty, binary, 4096/4097-byte, disabled, 64/65-path, and 32768/32769-byte repositories`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			smallRepo := t.TempDir()
			initGitRepo(t, smallRepo)
			_ = os.WriteFile(filepath.Join(smallRepo, "a.txt"), []byte("hello\nworld\n"), 0o644)
			_ = os.WriteFile(filepath.Join(smallRepo, "empty.txt"), nil, 0o644)
			_ = os.WriteFile(filepath.Join(smallRepo, "bin.dat"), []byte{0, 1, 2}, 0o644)
			_ = os.WriteFile(filepath.Join(smallRepo, "exact4096.txt"), bytes.Repeat([]byte("e"), 4096), 0o644)
			_ = os.WriteFile(filepath.Join(smallRepo, "big.txt"), bytes.Repeat([]byte("a"), 4097), 0o644)
			tl := &tools.Tools{Root: smallRepo, Session: w.isolatedSession(smallRepo), Enabled: []string{tools.ListFilesTool, tools.ReadFileTool}}
			snap := tl.Snapshot()
			var smallErr error
			if !strings.HasPrefix(snap, tools.SnapshotHeader+"\n\nlist_files:\n") ||
				!strings.Contains(snap, "read_file \"a.txt\":\n1\thello\n2\tworld") ||
				!strings.Contains(snap, "read_file \"empty.txt\":\n"+tools.EmptyFileText) ||
				!strings.Contains(snap, "read_file \"exact4096.txt\":\n1\t") ||
				!strings.Contains(snap, "bin.dat") || !strings.Contains(snap, "big.txt") ||
				strings.Contains(snap, "read_file \"bin.dat\":") || strings.Contains(snap, "read_file \"big.txt\":") {
				smallErr = fmt.Errorf("unexpected small snapshot:\n%s", snap)
			}
			w.record("loop5-snap-small", smallErr)

			var boundErr error
			if (&tools.Tools{Root: smallRepo, Session: w.isolatedSession(smallRepo), Enabled: []string{tools.ListFilesTool}}).Snapshot() != "" {
				boundErr = errors.New("snapshot non-empty without read_file")
			}
			if (&tools.Tools{Root: smallRepo, Session: w.isolatedSession(smallRepo), Enabled: []string{tools.ReadFileTool}}).Snapshot() != "" {
				boundErr = errors.New("snapshot non-empty without list_files")
			}
			exact64Repo := t.TempDir()
			initGitRepo(t, exact64Repo)
			for i := 0; i < 64; i++ {
				_ = os.WriteFile(filepath.Join(exact64Repo, fmt.Sprintf("f%02d.txt", i)), []byte("x"), 0o644)
			}
			if (&tools.Tools{Root: exact64Repo, Session: w.isolatedSession(exact64Repo), Enabled: []string{tools.ListFilesTool, tools.ReadFileTool}}).Snapshot() == "" {
				boundErr = errors.New("snapshot empty with exactly 64 paths")
			}
			manyRepo := t.TempDir()
			initGitRepo(t, manyRepo)
			for i := 0; i < 65; i++ {
				_ = os.WriteFile(filepath.Join(manyRepo, fmt.Sprintf("f%02d.txt", i)), []byte("x"), 0o644)
			}
			if (&tools.Tools{Root: manyRepo, Session: w.isolatedSession(manyRepo), Enabled: []string{tools.ListFilesTool, tools.ReadFileTool}}).Snapshot() != "" {
				boundErr = errors.New("snapshot non-empty with 65 paths")
			}
			exact32768Repo := t.TempDir()
			initGitRepo(t, exact32768Repo)
			for i := 0; i < 8; i++ {
				_ = os.WriteFile(filepath.Join(exact32768Repo, fmt.Sprintf("h%d.txt", i)), bytes.Repeat([]byte("x"), 4096), 0o644)
			}
			if (&tools.Tools{Root: exact32768Repo, Session: w.isolatedSession(exact32768Repo), Enabled: []string{tools.ListFilesTool, tools.ReadFileTool}}).Snapshot() == "" {
				boundErr = errors.New("snapshot empty with exactly 32768 shown bytes")
			}
			heavyRepo := t.TempDir()
			initGitRepo(t, heavyRepo)
			for i := 0; i < 8; i++ {
				_ = os.WriteFile(filepath.Join(heavyRepo, fmt.Sprintf("h%d.txt", i)), bytes.Repeat([]byte("x"), 4096), 0o644)
			}
			_ = os.WriteFile(filepath.Join(heavyRepo, "extra.txt"), []byte("x"), 0o644)
			if (&tools.Tools{Root: heavyRepo, Session: w.isolatedSession(heavyRepo), Enabled: []string{tools.ListFilesTool, tools.ReadFileTool}}).Snapshot() != "" {
				boundErr = errors.New("snapshot non-empty with 32769 shown bytes")
			}
			w.record("loop5-snap-bounds", boundErr)
		}),
		step(`small repositories emit SnapshotHeader, list_files, numbered small UTF-8 files, \(empty file\), and list-only entries for binary and >4096-byte files`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop5-snap-small")
		}),
		step(`snapshots return empty when read_file or list_files is disabled, paths exceed 64, or shown bytes exceed 32768`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop5-snap-bounds")
		}),

		step(`a cut numbered read_file with an end_line past EOF is followed by reads across ResumeSession`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.signInChatGPT()
			var lines []string
			for i := 1; i <= 500; i++ {
				lines = append(lines, fmt.Sprintf("line-%03d-%s", i, strings.Repeat("x", 50)))
			}
			_ = os.WriteFile(filepath.Join(w.root, "long.txt"), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "other.txt"), []byte("a\nb\nc\n"), 0o644)
			sessDir := filepath.Join(w.tmp, "cut-sess")

			srv1 := newFakeResponsesServer(t, []fakeExchange{{
				items: []map[string]any{fnCall("cut1", "read_file", map[string]any{"path": "long.txt", "start_line": 1, "end_line": 9999})},
			}})
			var ev1 []api.Event
			sSys1 := w.providerSession(srv1.srv.URL)
			sess1, err := loop.NewSession(loop.SessionConfig{
				Root: w.root, Role: provider.Role{Provider: "chatgpt", Model: "m"}, Dir: sessDir,
				Client: provider.NewClient("spec"), Session: sSys1, Emit: func(e api.Event) { ev1 = append(ev1, e) },
			})
			if err != nil {
				w.record("loop5-cut", err)
				return
			}
			_, err = sess1.Round(context.Background(), "read", func(ctx context.Context) ([]string, error) { return nil, nil })
			var cutFrom, cutTo int
			var cutErr error
			if err != nil {
				cutErr = err
			} else {
				for _, e := range ev1 {
					if e.Type == api.EventToolResult && e.Fields["call_id"] == "cut1" {
						om, _ := e.Fields["omitted_lines"].([]int)
						if e.Fields["cut"] != true || len(om) != 2 || om[0] < 1 || om[1] > 500 || om[0] > om[1] {
							cutErr = fmt.Errorf("bad omitted_lines on cut1: %v", e.Fields)
						} else {
							cutFrom, cutTo = om[0], om[1]
						}
					}
				}
				if cutFrom == 0 {
					cutErr = errors.New("cut1 omitted_lines not observed")
				}
				rawSess, rerr := os.ReadFile(filepath.Join(sessDir, "session.json"))
				if rerr != nil || !strings.Contains(string(rawSess), `"cut_reads"`) || !strings.Contains(string(rawSess), `"cut1"`) {
					cutErr = fmt.Errorf("session.json missing cut_reads: err=%v", rerr)
				}
			}
			w.record("loop5-cut", cutErr)

			endRec := min(cutTo, cutFrom+4)
			wantRecovered := endRec - cutFrom + 1
			srv2 := newFakeResponsesServer(t, []fakeExchange{{
				items: []map[string]any{
					fnCall("rec1", "read_file", map[string]any{"path": "./long.txt", "start_line": cutFrom, "end_line": endRec}),
					fnCall("oth1", "read_file", map[string]any{"path": "other.txt", "start_line": 1, "end_line": 3}),
					fnCall("out1", "read_file", map[string]any{"path": "long.txt", "start_line": 1, "end_line": 2}),
				},
			}})
			var ev2 []api.Event
			sSys2 := w.providerSession(srv2.srv.URL)
			sess2, err := loop.ResumeSession(loop.SessionConfig{
				Root: w.root, Role: provider.Role{Provider: "chatgpt", Model: "m"}, Dir: sessDir,
				Client: provider.NewClient("spec"), Session: sSys2, Emit: func(e api.Event) { ev2 = append(ev2, e) },
			})
			var recErr, nonRecErr error
			if err != nil {
				recErr, nonRecErr = err, err
			} else if _, err := sess2.Round(context.Background(), "recover", func(ctx context.Context) ([]string, error) { return nil, nil }); err != nil {
				recErr, nonRecErr = err, err
			} else {
				foundRec := false
				for _, e := range ev2 {
					if e.Type != api.EventToolResult {
						continue
					}
					switch e.Fields["call_id"] {
					case "rec1":
						recs, _ := e.Fields["recovers"].([]map[string]any)
						if len(recs) != 1 || recs[0]["call_id"] != "cut1" || recs[0]["lines"] != wantRecovered {
							recErr = fmt.Errorf("bad recovers on rec1: %v want lines=%d", recs, wantRecovered)
						}
						foundRec = true
					case "oth1", "out1":
						if _, has := e.Fields["recovers"]; has {
							nonRecErr = fmt.Errorf("unexpected recovers on %v: %v", e.Fields["call_id"], e.Fields["recovers"])
						}
					}
				}
				if !foundRec {
					recErr = errors.New("rec1 event missing")
				}
			}
			w.record("loop5-rec", recErr)
			w.record("loop5-nonrec", nonRecErr)
		}),
		step(`the cut read emits omitted_lines excluding the EOF notice line and persists cut_reads in session.json`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop5-cut")
		}),
		step(`a resumed read covering omitted lines emits recovers with the original call_id and exact overlap count`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop5-rec")
		}),
		step(`reads of another file or outside the omitted range omit recovers`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "loop5-nonrec")
		}),
	}
}

type funcRequester func(ctx context.Context, r loop.Request) (*provider.Response, []any, error)

func (f funcRequester) Request(ctx context.Context, r loop.Request) (*provider.Response, []any, error) {
	return f(ctx, r)
}

type funcObserver func(record map[string]any)

func (f funcObserver) Attempt(record map[string]any) { f(record) }

type funcGit struct {
	fn func(args ...string) (tools.GitResult, error)
}

func (g *funcGit) Run(args ...string) (tools.GitResult, error) { return g.fn(args...) }

func (g *funcGit) Head() string { return "" }

func (g *funcGit) Tree(string, []string) (string, error) { return "", nil }

func mustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
