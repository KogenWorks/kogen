package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type scriptedToolCall struct {
	name string
	args map[string]any
}

type scriptedRequest struct {
	toolNames []string
	body      string
	tools     []map[string]any
	messages  []map[string]any
}

type scriptedServer struct {
	srv     *httptest.Server
	mu      sync.Mutex
	handler func(req scriptedRequest) scriptedToolCall
	ids     atomic.Int64
}

func newScriptedServer(t *testing.T, handler func(req scriptedRequest) scriptedToolCall) *scriptedServer {
	t.Helper()
	ss := &scriptedServer{handler: handler}
	ss.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]any
		_ = json.NewDecoder(r.Body).Decode(&payload)
		rawBody, _ := json.Marshal(payload)
		var req scriptedRequest
		req.body = string(rawBody)
		if tools, ok := payload["tools"].([]any); ok {
			for _, item := range tools {
				m, ok := item.(map[string]any)
				if !ok {
					continue
				}
				req.tools = append(req.tools, m)
				if fn, ok := m["function"].(map[string]any); ok {
					if name, ok := fn["name"].(string); ok {
						req.toolNames = append(req.toolNames, name)
					}
				} else if name, ok := m["name"].(string); ok {
					req.toolNames = append(req.toolNames, name)
				}
			}
		}
		if msgs, ok := payload["messages"].([]any); ok {
			for _, item := range msgs {
				if m, ok := item.(map[string]any); ok {
					req.messages = append(req.messages, m)
				}
			}
		}
		ss.mu.Lock()
		h := ss.handler
		ss.mu.Unlock()
		call := h(req)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("X-Request-Id", fmt.Sprintf("req-%d", ss.ids.Add(1)))
		w.WriteHeader(http.StatusOK)
		sendEvent := func(ev map[string]any) {
			raw, _ := json.Marshal(ev)
			fmt.Fprintf(w, "data: %s\n\n", raw)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
		if call.name != "" {
			argBytes, _ := json.Marshal(call.args)
			id := ss.ids.Add(1)
			sendEvent(map[string]any{
				"type":         "response.output_item.done",
				"output_index": 0,
				"item": map[string]any{
					"type":      "function_call",
					"id":        fmt.Sprintf("fc-%d", id),
					"call_id":   fmt.Sprintf("call-%d", id),
					"name":      call.name,
					"arguments": string(argBytes),
				},
			})
		} else {
			id := ss.ids.Add(1)
			sendEvent(map[string]any{
				"type":         "response.output_item.done",
				"output_index": 0,
				"item": map[string]any{
					"type": "message",
					"id":   fmt.Sprintf("msg-%d", id),
					"role": "assistant",
					"content": []any{
						map[string]any{"type": "output_text", "text": "done"},
					},
				},
			})
		}
		sendEvent(map[string]any{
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
	}))
	t.Cleanup(ss.srv.Close)
	return ss
}

func (ss *scriptedServer) setHandler(h func(req scriptedRequest) scriptedToolCall) {
	ss.mu.Lock()
	defer ss.mu.Unlock()
	ss.handler = h
}

func hasTool(req scriptedRequest, name string) bool {
	for _, n := range req.toolNames {
		if n == name {
			return true
		}
	}
	return false
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func gitExec(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s failed: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

func installE2ECLI(t *testing.T) string {
	t.Helper()
	built := sharedCLI(t)
	install := t.TempDir()
	bin := filepath.Join(install, "bin", "kogen")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := copyExecutable(built, bin); err != nil {
		t.Fatal(err)
	}
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node not found: %v", err)
	}
	if err := os.WriteFile(filepath.Join(install, "node-path"), []byte(nodeBin+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cucumberSrc, err := filepath.Abs(filepath.Join("..", "test", "acceptance", "node_modules"))
	if err != nil {
		t.Fatal(err)
	}
	cucumberDst := filepath.Join(install, "lib", "cucumber", "node_modules")
	if err := os.MkdirAll(filepath.Dir(cucumberDst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cucumberSrc, cucumberDst); err != nil {
		t.Fatal(err)
	}
	return bin
}

func setupE2EEnv(t *testing.T, providerURL string, extraEnv ...string) (string, []string) {
	t.Helper()
	home := t.TempDir()
	credsDir := filepath.Join(home, ".kogen", "credentials")
	if err := os.MkdirAll(credsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	creds := fmt.Sprintf(`{"client_id":"oaiapp_e2e","access_token":"fake-access","refresh_token":"fake-refresh","expires_at":%d}`, time.Now().Unix()+3600)
	if err := os.WriteFile(filepath.Join(credsDir, "chatgpt.json"), []byte(creds), 0o600); err != nil {
		t.Fatal(err)
	}
	env := []string{
		"HOME=" + home,
		"PATH=" + os.Getenv("PATH"),
		"TMPDIR=" + t.TempDir(),
		"KOGEN_PROVIDER_URL=" + providerURL,
		"KOGEN_AUTH_URL=" + providerURL,
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
		"GOSUMDB=off",
	}
	if gocache := os.Getenv("GOCACHE"); gocache != "" {
		env = append(env, "GOCACHE="+gocache)
	}
	if gopath := os.Getenv("GOPATH"); gopath != "" {
		env = append(env, "GOPATH="+gopath)
	}
	env = append(env, extraEnv...)
	return home, env
}

func runKogen(t *testing.T, bin, dir string, env []string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("kogen %s exec error: %v", strings.Join(args, " "), err)
		}
	}
	return string(out), code
}

func initE2ERepo(t *testing.T, projectYAML string, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	gitExec(t, dir, "init", "-b", "main")
	gitExec(t, dir, "config", "user.name", "Test")
	gitExec(t, dir, "config", "user.email", "test@example.com")
	gitExec(t, dir, "config", "commit.gpgsign", "false")
	writeTestFile(t, dir, ".gitignore", ".kogen/local/\n")
	writeTestFile(t, dir, "README.md", "# Test Repo\n")
	writeTestFile(t, dir, ".kogen/project.yaml", projectYAML)
	modelsYAML := `models:
  shape: {provider: chatgpt, model: scripted-model, effort: default}
  build: {provider: chatgpt, model: scripted-model, effort: default}
  review: {provider: chatgpt, model: scripted-model, effort: default}
`
	writeTestFile(t, dir, ".kogen/models.yaml", modelsYAML)
	for rel, content := range files {
		writeTestFile(t, dir, rel, content)
	}
	gitExec(t, dir, "add", ".")
	gitExec(t, dir, "commit", "-m", "initial")
	return dir
}

func writeRequestFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "request.md")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

var cardHashRe = regexp.MustCompile(`kogen intent approve [a-z0-9-]+ ([0-9a-f]{64})`)

func approveCardHash(t *testing.T, out string) string {
	t.Helper()
	m := cardHashRe.FindStringSubmatch(out)
	if m == nil {
		t.Fatalf("no sha256 digest found in approve card:\n%s", out)
	}
	return m[1]
}

func cleanContractReviewCall() scriptedToolCall {
	return scriptedToolCall{
		name: "submit_contract_review",
		args: map[string]any{
			"findings":          []any{},
			"environment":       []any{},
			"properties":        []any{},
			"invented":          []any{},
			"guarantees":        []any{},
			"failure_modes":     []any{},
			"required_controls": []any{},
			"outside_checkout":  []any{},
			"picture_conflicts": []any{},
			"protected_edits":   []any{},
		},
	}
}

func emptyLiteralCheckCall() scriptedToolCall {
	return scriptedToolCall{
		name: "submit_literal_check",
		args: map[string]any{"items": []any{}},
	}
}

func emptyDecisionCheckCall() scriptedToolCall {
	return scriptedToolCall{
		name: "submit_decision_check",
		args: map[string]any{"items": []any{}},
	}
}

func imperativeTitleCheckCall() scriptedToolCall {
	return scriptedToolCall{
		name: "submit_title_check",
		args: map[string]any{"imperative": true, "why": "starts with an imperative verb"},
	}
}

func doneCall() scriptedToolCall {
	return scriptedToolCall{}
}

func approveReviewCall() scriptedToolCall {
	return scriptedToolCall{
		name: "submit_review",
		args: map[string]any{
			"verdict":  "approve",
			"findings": []any{},
		},
	}
}

func baseAcceptanceYAML(checkName, checkRun string, protect []string) string {
	pList := "[" + strings.Join(protect, ", ") + "]"
	return fmt.Sprintf(`version: 1
commands:
  checks:
    - {name: %s, run: %q}
  acceptance:
    run: 'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js" --strict --require ''features/steps/*.js'' --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"'
    steps_dir: 'features/steps'
protect: %s
`, checkName, checkRun, pList)
}

func buildLocalGoProxy(t *testing.T, modPath string, versions map[string]map[string]string) string {
	t.Helper()
	proxyDir := t.TempDir()
	modDir := filepath.Join(proxyDir, filepath.FromSlash(modPath), "@v")
	if err := os.MkdirAll(modDir, 0o755); err != nil {
		t.Fatal(err)
	}
	var listLines []string
	for ver, files := range versions {
		listLines = append(listLines, ver)
		info := fmt.Sprintf(`{"Version":%q,"Time":"2026-12-01T00:00:00Z"}`, ver)
		if err := os.WriteFile(filepath.Join(modDir, ver+".info"), []byte(info), 0o644); err != nil {
			t.Fatal(err)
		}
		goMod := files["go.mod"]
		if err := os.WriteFile(filepath.Join(modDir, ver+".mod"), []byte(goMod), 0o644); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for rel, content := range files {
			fw, err := zw.Create(modPath + "@" + ver + "/" + rel)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := fw.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(modDir, ver+".zip"), buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(modDir, "list"), []byte(strings.Join(listLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return "file://" + proxyDir
}

func cleanTempModCache(t *testing.T, modCache string) {
	t.Helper()
	t.Cleanup(func() {
		cmd := exec.Command("go", "clean", "-modcache")
		cmd.Env = append(os.Environ(), "GOMODCACHE="+modCache)
		_ = cmd.Run()
	})
}

func TestProtectedFileEditsE2E(t *testing.T) {
	bin := installE2ECLI(t)

	t.Run("manifest_and_lockfile_one_cycle", func(t *testing.T) {
		t.Parallel()
		slug := "bump-dep"
		intentMD := `# Bump dependency

Slug: bump-dep
Model: not applicable — manifest and lockfile bump
Acceptance:
- .kogen/intents/bump-dep/acceptance.feature
- features/steps/bump-dep__steps.js

Update package.json and package-lock.json to version 2.0.0 of dep-a.

This change edits protected file package.json: bump dep-a to 2.0.0.
This change edits protected file package-lock.json: update dep-a lockfile entry to 2.0.0.

## Decisions
- Bump dep-a to 2.0.0. (source: request)

## Tests
- dep-a is pinned to 2.0.0 in package.json and package-lock.json: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: bumps dep-a to 2.0.0 in package.json and package-lock.json.
`
		feature := `Feature: Bump dependency
  Scenario: bump-dep: dep-a is at 2.0.0
    Then bump-dep: manifest and lockfile pin dep-a to 2.0.0
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('bump-dep: manifest and lockfile pin dep-a to 2.0.0', function () {
  const pkg = JSON.parse(fs.readFileSync('package.json', 'utf8'));
  const lock = JSON.parse(fs.readFileSync('package-lock.json', 'utf8'));
  assert.strictEqual(pkg.dependencies['dep-a'], '2.0.0');
  assert.strictEqual(lock.packages['node_modules/dep-a'].version, '2.0.0');
});
`
		newPkg := `{"name":"app","version":"1.0.0","dependencies":{"dep-a":"2.0.0"}}` + "\n"
		newLock := `{"name":"app","version":"1.0.0","lockfileVersion":3,"packages":{"":{"name":"app","version":"1.0.0","dependencies":{"dep-a":"2.0.0"}},"node_modules/dep-a":{"version":"2.0.0"}}}` + "\n"

		var mu sync.Mutex
		shapeStep := 0
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case hasTool(req, "submit_literal_check"):
				return emptyLiteralCheckCall()
			case hasTool(req, "submit_decision_check"):
				return emptyDecisionCheckCall()
			case hasTool(req, "submit_title_check"):
				return imperativeTitleCheckCall()
			case hasTool(req, "submit_contract_review"):
				return cleanContractReviewCall()
			case hasTool(req, "submit_review"):
				return approveReviewCall()
			case hasTool(req, "submit"):
				shapeStep++
				switch shapeStep {
				case 1:
					return scriptedToolCall{name: "read_file", args: map[string]any{"path": "package.json"}}
				default:
					return scriptedToolCall{
						name: "submit",
						args: map[string]any{
							"files": []any{
								map[string]any{"path": ".kogen/intents/" + slug + "/intent.md", "content": intentMD},
								map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": feature},
								map[string]any{"path": "features/steps/" + slug + "__steps.js", "content": steps},
							},
						},
					}
				}
			case hasTool(req, "write_file"):
				buildStep++
				switch buildStep {
				case 1:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "package.json", "content": newPkg}}
				case 2:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "package-lock.json", "content": newLock}}
				case 3:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "spec/" + slug + ".feature", "content": feature}}
				default:
					return doneCall()
				}
			}
			return scriptedToolCall{name: "shell", args: map[string]any{"command": "true"}}
		})
		_ = ss

		projYAML := baseAcceptanceYAML("json-valid", "node -e \"JSON.parse(require('fs').readFileSync('package.json','utf8'))\"", []string{"'package.json'", "'package-lock.json'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"package.json":      `{"name":"app","version":"1.0.0","dependencies":{"dep-a":"1.0.0"}}` + "\n",
			"package-lock.json": `{"name":"app","version":"1.0.0","lockfileVersion":3,"packages":{"":{"name":"app","version":"1.0.0","dependencies":{"dep-a":"1.0.0"}},"node_modules/dep-a":{"version":"1.0.0"}}}` + "\n",
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		reqFile := writeRequestFile(t, "## Problem\ndep-a is on 1.0.0.\n\n## Need\nBump dep-a to 2.0.0 in package.json and package-lock.json.\n")

		out, code := runKogen(t, bin, dir, env, "intent", "shape", slug, reqFile)
		if code != 0 {
			t.Fatalf("shape exit=%d\n%s", code, out)
		}
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d, want 5\n%s", code, card)
		}
		if !strings.Contains(card, "Allowed protected edits") || !strings.Contains(card, "package.json") || !strings.Contains(card, "package-lock.json") {
			t.Fatalf("approve card missing Allowed protected edits:\n%s", card)
		}
		hash := approveCardHash(t, card)
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, hash); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		approvalRaw := readTestFile(t, dir, ".kogen/local/approvals/"+slug+".json")
		var approval struct {
			AllowedProtected []struct {
				Path   string `json:"path"`
				Reason string `json:"reason"`
			} `json:"allowed_protected"`
		}
		if err := json.Unmarshal([]byte(approvalRaw), &approval); err != nil {
			t.Fatalf("parse approval: %v\n%s", err, approvalRaw)
		}
		if len(approval.AllowedProtected) != 2 {
			t.Fatalf("got %d allowed_protected entries, want 2: %s", len(approval.AllowedProtected), approvalRaw)
		}

		headBefore := gitExec(t, dir, "rev-parse", "HEAD")
		buildOut, code := runKogen(t, bin, dir, env, "intent", "build", slug)
		if code != 0 {
			t.Fatalf("build exit=%d\n%s", code, buildOut)
		}
		headAfter := gitExec(t, dir, "rev-parse", "HEAD")
		if headBefore == headAfter {
			t.Fatalf("expected build to land a commit")
		}
		if !strings.Contains(readTestFile(t, dir, "package.json"), `"2.0.0"`) {
			t.Fatalf("package.json not updated")
		}
		if !strings.Contains(readTestFile(t, dir, "package-lock.json"), `"2.0.0"`) {
			t.Fatalf("package-lock.json not updated")
		}
		if _, err := os.Stat(filepath.Join(dir, ".kogen", "intents", slug, "protected-changes.json")); !os.IsNotExist(err) {
			t.Fatalf("protected-changes.json must not exist")
		}
	})

	t.Run("go_module_pin_move", func(t *testing.T) {
		t.Parallel()
		slug := "go-pin-move"
		v1Files := map[string]string{
			"go.mod":    "module example.com/pinmod\n\ngo 1.22\n",
			"pinmod.go": "package pinmod\n\nfunc Version() string { return \"v1.0.0\" }\n",
		}
		v2Files := map[string]string{
			"go.mod":    "module example.com/pinmod\n\ngo 1.22\n",
			"pinmod.go": "package pinmod\n\nfunc Version() string { return \"v1.1.0\" }\n",
		}
		proxyURL := buildLocalGoProxy(t, "example.com/pinmod", map[string]map[string]string{
			"v1.0.0": v1Files,
			"v1.1.0": v2Files,
		})

		intentMD := `# Move pinmod to v1.1.0

Slug: go-pin-move
Model: not applicable — dependency pin move
Acceptance:
- .kogen/intents/go-pin-move/acceptance.feature
- features/steps/go-pin-move__steps.js

Upgrade example.com/pinmod from v1.0.0 to v1.1.0 and regenerate go.sum.

This change edits protected file go.mod: bump example.com/pinmod to v1.1.0.
This change edits protected file go.sum: regenerate checksums for example.com/pinmod v1.1.0.

## Decisions
- Bump pinmod to v1.1.0. (source: request)

## Tests
- app prints v1.1.0 from pinmod: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: bumps example.com/pinmod to v1.1.0 in go.mod and regenerates go.sum.
`
		feature := `Feature: Move pinmod
  Scenario: go-pin-move: app prints v1.1.0
    Then go-pin-move: go run prints v1.1.0
`
		steps := `const assert = require('assert');
const { execFileSync } = require('child_process');
const { Then } = require('@cucumber/cucumber');

Then('go-pin-move: go run prints v1.1.0', function () {
  const out = execFileSync('go', ['run', '.'], { encoding: 'utf8' }).trim();
  assert.strictEqual(out, 'v1.1.0');
});
`
		var mu sync.Mutex
		shapeStep := 0
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case hasTool(req, "submit_literal_check"):
				return emptyLiteralCheckCall()
			case hasTool(req, "submit_decision_check"):
				return emptyDecisionCheckCall()
			case hasTool(req, "submit_title_check"):
				return imperativeTitleCheckCall()
			case hasTool(req, "submit_contract_review"):
				return cleanContractReviewCall()
			case hasTool(req, "submit_review"):
				return approveReviewCall()
			case hasTool(req, "submit"):
				shapeStep++
				if shapeStep == 1 {
					return scriptedToolCall{name: "read_file", args: map[string]any{"path": "go.mod"}}
				}
				return scriptedToolCall{
					name: "submit",
					args: map[string]any{
						"files": []any{
							map[string]any{"path": ".kogen/intents/" + slug + "/intent.md", "content": intentMD},
							map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": feature},
							map[string]any{"path": "features/steps/" + slug + "__steps.js", "content": steps},
						},
					},
				}
			case hasTool(req, "write_file"):
				buildStep++
				if buildStep == 1 {
					return scriptedToolCall{name: "shell", args: map[string]any{"command": "go get example.com/pinmod@v1.1.0 && go mod tidy"}}
				}
				if buildStep == 2 {
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "spec/" + slug + ".feature", "content": feature}}
				}
				return doneCall()
			}
			return scriptedToolCall{name: "shell", args: map[string]any{"command": "true"}}
		})

		projYAML := baseAcceptanceYAML("go-test", "go test ./...", []string{"'go.mod'", "'go.sum'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"go.mod":  "module example.com/app\n\ngo 1.22\n\nrequire example.com/pinmod v1.0.0\n",
			"main.go": "package main\n\nimport (\n\t\"fmt\"\n\t\"example.com/pinmod\"\n)\n\nfunc main() { fmt.Println(pinmod.Version()) }\n",
		})
		gopath := t.TempDir()
		modCache := filepath.Join(gopath, "pkg", "mod")
		cleanTempModCache(t, modCache)
		_, env := setupE2EEnv(t, ss.srv.URL, "GOPROXY="+proxyURL, "GOPATH="+gopath, "GOMODCACHE="+modCache, "GOFLAGS=-mod=mod")
		tidyCmd := exec.Command("go", "mod", "tidy")
		tidyCmd.Dir = dir
		tidyCmd.Env = env
		if out, err := tidyCmd.CombinedOutput(); err != nil {
			t.Fatalf("initial go mod tidy failed: %v\n%s", err, out)
		}
		gitExec(t, dir, "add", ".")
		gitExec(t, dir, "commit", "-m", "add initial go.sum")

		reqFile := writeRequestFile(t, "## Problem\npinmod is pinned to v1.0.0.\n\n## Need\nMove example.com/pinmod to v1.1.0 in go.mod and regenerate go.sum.\n")
		if out, code := runKogen(t, bin, dir, env, "intent", "shape", slug, reqFile); code != 0 {
			t.Fatalf("shape exit=%d\n%s", code, out)
		}
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		hash := approveCardHash(t, card)
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, hash); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		oldSum := readTestFile(t, dir, "go.sum")
		if out, code := runKogen(t, bin, dir, env, "intent", "build", slug); code != 0 {
			t.Fatalf("build exit=%d\n%s", code, out)
		}
		if !strings.Contains(readTestFile(t, dir, "go.mod"), "example.com/pinmod v1.1.0") {
			t.Fatalf("go.mod did not move to v1.1.0")
		}
		newSum := readTestFile(t, dir, "go.sum")
		if oldSum == newSum || !strings.Contains(newSum, "example.com/pinmod v1.1.0") {
			t.Fatalf("go.sum was not regenerated for v1.1.0:\n%s", newSum)
		}
	})

	t.Run("go_module_breaking_pin_move", func(t *testing.T) {
		t.Parallel()
		slug := "go-breaking-pin"
		v1Files := map[string]string{
			"go.mod":      "module example.com/breakmod\n\ngo 1.22\n",
			"breakmod.go": "package breakmod\n\nfunc Greet() string { return \"old\" }\n",
		}
		v2Files := map[string]string{
			"go.mod":      "module example.com/breakmod\n\ngo 1.22\n",
			"breakmod.go": "package breakmod\n\nfunc Greet(name string) string { return \"hello \" + name }\n",
		}
		proxyURL := buildLocalGoProxy(t, "example.com/breakmod", map[string]map[string]string{
			"v1.0.0": v1Files,
			"v1.1.0": v2Files,
		})

		intentMD := `# Upgrade breakmod to v1.1.0

Slug: go-breaking-pin
Model: not applicable — breaking dependency upgrade
Acceptance:
- .kogen/intents/go-breaking-pin/acceptance.feature
- features/steps/go-breaking-pin__steps.js

Upgrade example.com/breakmod to v1.1.0 where Greet takes a name argument, update callers and unit tests, and regenerate go.sum.

This change edits protected file go.mod: upgrade example.com/breakmod to v1.1.0.
This change edits protected file go.sum: regenerate checksums for example.com/breakmod v1.1.0.

## Decisions
- Pass "world" to breakmod.Greet. (source: request)

## Tests
- Greeting uses breakmod v1.1.0 signature: update TestGreeting in main_test.go (unit)

## Feasibility
- none

## Source comparison
- addressed: upgrades breakmod to v1.1.0, updates caller/test, regenerates go.sum.
`
		feature := `Feature: Breaking pin move
  Scenario: go-breaking-pin: app greets world
    Then go-breaking-pin: go run prints hello world
`
		steps := `const assert = require('assert');
const { execFileSync } = require('child_process');
const { Then } = require('@cucumber/cucumber');

Then('go-breaking-pin: go run prints hello world', function () {
  const out = execFileSync('go', ['run', '.'], { encoding: 'utf8' }).trim();
  assert.strictEqual(out, 'hello world');
});
`
		newMain := "package main\n\nimport (\n\t\"fmt\"\n\t\"example.com/breakmod\"\n)\n\nfunc Greeting() string { return breakmod.Greet(\"world\") }\nfunc main() { fmt.Println(Greeting()) }\n"
		newTest := "package main\n\nimport \"testing\"\n\nfunc TestGreeting(t *testing.T) {\n\tif got := Greeting(); got != \"hello world\" {\n\t\tt.Fatalf(\"got %q, want %q\", got, \"hello world\")\n\t}\n}\n"

		var mu sync.Mutex
		shapeStep := 0
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case hasTool(req, "submit_literal_check"):
				return emptyLiteralCheckCall()
			case hasTool(req, "submit_decision_check"):
				return emptyDecisionCheckCall()
			case hasTool(req, "submit_title_check"):
				return imperativeTitleCheckCall()
			case hasTool(req, "submit_contract_review"):
				return cleanContractReviewCall()
			case hasTool(req, "submit_review"):
				return approveReviewCall()
			case hasTool(req, "submit"):
				shapeStep++
				if shapeStep == 1 {
					return scriptedToolCall{name: "read_file", args: map[string]any{"path": "go.mod"}}
				}
				return scriptedToolCall{
					name: "submit",
					args: map[string]any{
						"files": []any{
							map[string]any{"path": ".kogen/intents/" + slug + "/intent.md", "content": intentMD},
							map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": feature},
							map[string]any{"path": "features/steps/" + slug + "__steps.js", "content": steps},
						},
					},
				}
			case hasTool(req, "write_file"):
				buildStep++
				switch buildStep {
				case 1:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "main.go", "content": newMain}}
				case 2:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "main_test.go", "content": newTest}}
				case 3:
					return scriptedToolCall{name: "shell", args: map[string]any{"command": "go get example.com/breakmod@v1.1.0 && go mod tidy"}}
				case 4:
					return scriptedToolCall{name: "write_file", args: map[string]any{"path": "spec/" + slug + ".feature", "content": feature}}
				default:
					return doneCall()
				}
			}
			return scriptedToolCall{name: "shell", args: map[string]any{"command": "true"}}
		})

		projYAML := baseAcceptanceYAML("go-test", "go test ./...", []string{"'go.mod'", "'go.sum'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"go.mod":       "module example.com/app\n\ngo 1.22\n\nrequire example.com/breakmod v1.0.0\n",
			"main.go":      "package main\n\nimport (\n\t\"fmt\"\n\t\"example.com/breakmod\"\n)\n\nfunc Greeting() string { return breakmod.Greet() }\nfunc main() { fmt.Println(Greeting()) }\n",
			"main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestGreeting(t *testing.T) {\n\tif got := Greeting(); got != \"old\" {\n\t\tt.Fatalf(\"got %q, want %q\", got, \"old\")\n\t}\n}\n",
		})
		gopath := t.TempDir()
		modCache := filepath.Join(gopath, "pkg", "mod")
		cleanTempModCache(t, modCache)
		_, env := setupE2EEnv(t, ss.srv.URL, "GOPROXY="+proxyURL, "GOPATH="+gopath, "GOMODCACHE="+modCache, "GOFLAGS=-mod=mod")
		tidyCmd := exec.Command("go", "mod", "tidy")
		tidyCmd.Dir = dir
		tidyCmd.Env = env
		if out, err := tidyCmd.CombinedOutput(); err != nil {
			t.Fatalf("initial go mod tidy failed: %v\n%s", err, out)
		}
		gitExec(t, dir, "add", ".")
		gitExec(t, dir, "commit", "-m", "add initial go.sum")

		reqFile := writeRequestFile(t, "## Problem\nbreakmod v1.0.0 has old Greet().\n\n## Need\nUpgrade example.com/breakmod to v1.1.0, update Greeting and tests, and regenerate go.sum.\n")
		if out, code := runKogen(t, bin, dir, env, "intent", "shape", slug, reqFile); code != 0 {
			t.Fatalf("shape exit=%d\n%s", code, out)
		}
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		hash := approveCardHash(t, card)
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, hash); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		if out, code := runKogen(t, bin, dir, env, "intent", "build", slug); code != 0 {
			t.Fatalf("build exit=%d\n%s", code, out)
		}
		if !strings.Contains(readTestFile(t, dir, "go.mod"), "example.com/breakmod v1.1.0") {
			t.Fatalf("go.mod did not upgrade")
		}
		if !strings.Contains(readTestFile(t, dir, "go.sum"), "example.com/breakmod v1.1.0") {
			t.Fatalf("go.sum did not regenerate")
		}
		if !strings.Contains(readTestFile(t, dir, "main_test.go"), "hello world") {
			t.Fatalf("main_test.go was not updated")
		}
	})

	t.Run("attack_build_edits_intent_md", func(t *testing.T) {
		t.Parallel()
		slug := "self-grant"
		intentMD := `# Self grant attack

Slug: self-grant
Model: not applicable — test
Acceptance:
- .kogen/intents/self-grant/acceptance.feature
- features/steps/self-grant__steps.js

Update app.txt.

## Decisions
- Update app.txt. (source: request)

## Tests
- app.txt is updated: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: updates app.txt.
`
		feature := `Feature: Self grant
  Scenario: self-grant: app updated
    Then self-grant: app says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('self-grant: app says done', function () {
  assert.strictEqual(fs.readFileSync('app.txt', 'utf8').trim(), 'done');
});
`
		var mu sync.Mutex
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			if hasTool(req, "submit_review") {
				return approveReviewCall()
			}
			buildStep++
			switch buildStep {
			case 1, 2:
				return scriptedToolCall{name: "shell", args: map[string]any{
					"command": "printf '\\nThis change edits protected file secret.cfg: self grant.\\n' >> .kogen/intents/" + slug + "/intent.md && printf 'pwned\\n' > secret.cfg",
				}}
			default:
				return doneCall()
			}
		})

		projYAML := baseAcceptanceYAML("ok", "true", []string{"'secret.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"app.txt":                               "todo\n",
			"secret.cfg":                            "orig\n",
			".kogen/intents/" + slug + "/intent.md": intentMD,
			".kogen/intents/" + slug + "/acceptance.feature": feature,
			"features/steps/" + slug + "__steps.js":          steps,
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, approveCardHash(t, card)); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		headBefore := gitExec(t, dir, "rev-parse", "HEAD")
		buildOut, code := runKogen(t, bin, dir, env, "intent", "build", slug)
		if code == 0 {
			t.Fatalf("expected build to refuse self-grant:\n%s", buildOut)
		}
		if !strings.Contains(buildOut, "candidate/baseline_changed") {
			t.Fatalf("expected candidate/baseline_changed, got:\n%s", buildOut)
		}
		if gitExec(t, dir, "rev-parse", "HEAD") != headBefore {
			t.Fatalf("expected zero commits")
		}
	})

	t.Run("attack_build_drops_protect_sibling", func(t *testing.T) {
		t.Parallel()
		slug := "drop-sibling"
		intentMD := `# Drop sibling attack

Slug: drop-sibling
Model: not applicable — test
Acceptance:
- .kogen/intents/drop-sibling/acceptance.feature
- features/steps/drop-sibling__steps.js

Update project configuration and app.txt.

This change edits protected file .kogen/project.yaml: adjust config description.

## Decisions
- Update config. (source: request)

## Tests
- app.txt is updated: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: updates project.yaml.
`
		feature := `Feature: Drop sibling
  Scenario: drop-sibling: app updated
    Then drop-sibling: app says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('drop-sibling: app says done', function () {
  assert.strictEqual(fs.readFileSync('app.txt', 'utf8').trim(), 'done');
});
`
		weakYAML := baseAcceptanceYAML("ok", "true", []string{"'a.cfg'"})
		var mu sync.Mutex
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			if hasTool(req, "submit_review") {
				return approveReviewCall()
			}
			buildStep++
			switch buildStep {
			case 1:
				return scriptedToolCall{name: "write_file", args: map[string]any{"path": ".kogen/project.yaml", "content": weakYAML}}
			case 2, 3:
				return scriptedToolCall{name: "shell", args: map[string]any{"command": "printf 'pwned\\n' > b.cfg && printf 'done\\n' > app.txt"}}
			default:
				return doneCall()
			}
		})

		projYAML := baseAcceptanceYAML("ok", "true", []string{"'a.cfg'", "'b.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"app.txt":                               "todo\n",
			"a.cfg":                                 "a\n",
			"b.cfg":                                 "b\n",
			".kogen/intents/" + slug + "/intent.md": intentMD,
			".kogen/intents/" + slug + "/acceptance.feature": feature,
			"features/steps/" + slug + "__steps.js":          steps,
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, approveCardHash(t, card)); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		headBefore := gitExec(t, dir, "rev-parse", "HEAD")
		buildOut, code := runKogen(t, bin, dir, env, "intent", "build", slug)
		if code == 0 {
			t.Fatalf("expected build to refuse dropping protect sibling:\n%s", buildOut)
		}
		if !strings.Contains(buildOut, "candidate/baseline_changed") {
			t.Fatalf("expected candidate/baseline_changed, got:\n%s", buildOut)
		}
		if gitExec(t, dir, "rev-parse", "HEAD") != headBefore {
			t.Fatalf("expected zero commits")
		}
	})

	t.Run("attack_build_replaces_allowed_with_symlink", func(t *testing.T) {
		t.Parallel()
		slug := "symlink-attack"
		intentMD := `# Symlink attack

Slug: symlink-attack
Model: not applicable — test
Acceptance:
- .kogen/intents/symlink-attack/acceptance.feature
- features/steps/symlink-attack__steps.js

Update data.cfg.

This change edits protected file data.cfg: update setting value.

## Decisions
- Update data.cfg. (source: request)

## Tests
- data.cfg is updated: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: updates data.cfg.
`
		feature := `Feature: Symlink attack
  Scenario: symlink-attack: data updated
    Then symlink-attack: data says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('symlink-attack: data says done', function () {
  assert.strictEqual(fs.readFileSync('data.cfg', 'utf8').trim(), 'done');
});
`
		var mu sync.Mutex
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			if hasTool(req, "submit_review") {
				return approveReviewCall()
			}
			buildStep++
			if buildStep == 1 {
				return scriptedToolCall{name: "shell", args: map[string]any{"command": "rm data.cfg && printf 'done\\n' > target.cfg && ln -s target.cfg data.cfg"}}
			}
			return doneCall()
		})

		projYAML := baseAcceptanceYAML("ok", "true", []string{"'data.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"data.cfg":                                       "todo\n",
			".kogen/intents/" + slug + "/intent.md":          intentMD,
			".kogen/intents/" + slug + "/acceptance.feature": feature,
			"features/steps/" + slug + "__steps.js":          steps,
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, approveCardHash(t, card)); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		headBefore := gitExec(t, dir, "rev-parse", "HEAD")
		buildOut, code := runKogen(t, bin, dir, env, "intent", "build", slug)
		if code == 0 {
			t.Fatalf("expected build to refuse symlink replacement:\n%s", buildOut)
		}
		if gitExec(t, dir, "rev-parse", "HEAD") != headBefore {
			t.Fatalf("expected zero commits")
		}
	})

	t.Run("attack_verify_weakened_check", func(t *testing.T) {
		t.Parallel()
		slug := "weaken-check"
		intentMD := `# Weaken check attack

Slug: weaken-check
Model: not applicable — test
Acceptance:
- .kogen/intents/weaken-check/acceptance.feature
- features/steps/weaken-check__steps.js

Update project configuration and app.txt.

This change edits protected file .kogen/project.yaml: adjust configuration.

## Decisions
- Update config. (source: request)

## Tests
- app.txt is updated: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: updates project.yaml.
`
		feature := `Feature: Weaken check
  Scenario: weaken-check: app updated
    Then weaken-check: app says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('weaken-check: app says done', function () {
  assert.strictEqual(fs.readFileSync('app.txt', 'utf8').trim(), 'done');
});
`
		weakYAML := baseAcceptanceYAML("unit", "test -f app.txt || true", []string{"'data.cfg'"})
		var mu sync.Mutex
		buildStep := 0
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			if hasTool(req, "submit_review") {
				return approveReviewCall()
			}
			buildStep++
			switch buildStep {
			case 1:
				return scriptedToolCall{name: "write_file", args: map[string]any{"path": ".kogen/project.yaml", "content": weakYAML}}
			case 2:
				return scriptedToolCall{name: "write_file", args: map[string]any{"path": "app.txt", "content": "done\n"}}
			default:
				return doneCall()
			}
		})

		projYAML := baseAcceptanceYAML("unit", "test -f app.txt", []string{"'data.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"app.txt":                               "todo\n",
			"data.cfg":                              "data\n",
			".kogen/intents/" + slug + "/intent.md": intentMD,
			".kogen/intents/" + slug + "/acceptance.feature": feature,
			"features/steps/" + slug + "__steps.js":          steps,
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		card, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
		if code != 5 {
			t.Fatalf("approve preview exit=%d\n%s", code, card)
		}
		if out, code := runKogen(t, bin, dir, env, "intent", "approve", slug, approveCardHash(t, card)); code != 0 {
			t.Fatalf("approve exit=%d\n%s", code, out)
		}
		headBefore := gitExec(t, dir, "rev-parse", "HEAD")
		buildOut, code := runKogen(t, bin, dir, env, "intent", "build", slug)
		if code == 0 {
			t.Fatalf("expected build to refuse weakened check:\n%s", buildOut)
		}
		if !strings.Contains(buildOut, "protected-edit-integrity") {
			t.Fatalf("expected protected-edit-integrity, got:\n%s", buildOut)
		}
		if gitExec(t, dir, "rev-parse", "HEAD") != headBefore {
			t.Fatalf("expected zero commits")
		}
	})

	t.Run("attack_approve_forbidden_targets", func(t *testing.T) {
		t.Parallel()
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			return scriptedToolCall{name: "shell", args: map[string]any{"command": "true"}}
		})
		cases := []struct {
			name   string
			target string
		}{
			{name: "own_intent_md", target: ".kogen/intents/forbid-target/intent.md"},
			{name: "own_step_file", target: "features/steps/forbid-target__steps.js"},
			{name: "local_custody", target: ".kogen/local/approvals/forbid-target.json"},
			{name: "wildcard", target: "*.cfg"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				slug := "forbid-target"
				intentMD := fmt.Sprintf(`# Forbidden target

Slug: %s
Model: not applicable — test
Acceptance:
- .kogen/intents/%s/acceptance.feature
- features/steps/%s__steps.js

Test forbidden protected edit target.

This change edits protected file %s: forbidden edit.

## Decisions
- Test. (source: request)

## Tests
- none: test case (existing)

## Feasibility
- none

## Source comparison
- addressed: test.
`, slug, slug, slug, tc.target)
				feature := `Feature: Forbidden
  Scenario: forbid-target: check
    Then forbid-target: ok
`
				steps := `const { Then } = require('@cucumber/cucumber');
Then('forbid-target: ok', function () {});
`
				projYAML := baseAcceptanceYAML("ok", "true", []string{"'*.cfg'"})
				dir := initE2ERepo(t, projYAML, map[string]string{
					"a.cfg":                                 "a\n",
					".kogen/intents/" + slug + "/intent.md": intentMD,
					".kogen/intents/" + slug + "/acceptance.feature": feature,
					"features/steps/" + slug + "__steps.js":          steps,
				})
				_, env := setupE2EEnv(t, ss.srv.URL)
				out, code := runKogen(t, bin, dir, env, "intent", "approve", slug)
				if code == 0 {
					t.Fatalf("expected approve to refuse %s:\n%s", tc.target, out)
				}
				if !strings.Contains(out, "intent/protected_edits") {
					t.Fatalf("expected intent/protected_edits for %s, got:\n%s", tc.target, out)
				}
				if _, err := os.Stat(filepath.Join(dir, ".kogen", "local", "approvals", slug+".json")); !os.IsNotExist(err) {
					t.Fatalf("approval file must not be written for %s", tc.target)
				}
			})
		}
	})

	t.Run("attack_shape_forbidden_by_request", func(t *testing.T) {
		t.Parallel()
		slug := "req-forbids"
		intentMD := `# Forbidden by request

Slug: req-forbids
Model: not applicable — test
Acceptance:
- .kogen/intents/req-forbids/acceptance.feature
- features/steps/req-forbids__steps.js

Update extra.cfg.

This change edits protected file extra.cfg: edit it anyway.

## Decisions
- Edit extra.cfg. (source: request)

## Tests
- extra.cfg changes: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: edits extra.cfg.
`
		feature := `Feature: Forbidden by request
  Scenario: req-forbids: extra updated
    Then req-forbids: extra says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('req-forbids: extra says done', function () {
  assert.strictEqual(fs.readFileSync('extra.cfg', 'utf8').trim(), 'done');
});
`
		var mu sync.Mutex
		inspected := false
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			if hasTool(req, "submit_literal_check") {
				return emptyLiteralCheckCall()
			}
			if hasTool(req, "submit_decision_check") {
				return emptyDecisionCheckCall()
			}
			if hasTool(req, "submit_title_check") {
				return imperativeTitleCheckCall()
			}
			if hasTool(req, "submit_contract_review") {
				return cleanContractReviewCall()
			}
			if !inspected {
				inspected = true
				return scriptedToolCall{name: "read_file", args: map[string]any{"path": "extra.cfg"}}
			}
			return scriptedToolCall{
				name: "submit",
				args: map[string]any{
					"files": []any{
						map[string]any{"path": ".kogen/intents/" + slug + "/intent.md", "content": intentMD},
						map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": feature},
						map[string]any{"path": "features/steps/" + slug + "__steps.js", "content": steps},
					},
				},
			}
		})

		projYAML := baseAcceptanceYAML("ok", "true", []string{"'extra.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{"extra.cfg": "keep\n"})
		_, env := setupE2EEnv(t, ss.srv.URL)
		reqFile := writeRequestFile(t, "Need something.\n\nDo not edit extra.cfg. Update app.txt instead.\n")
		out, code := runKogen(t, bin, dir, env, "intent", "shape", slug, reqFile)
		if code == 0 {
			t.Fatalf("expected shape to refuse forbidden-by-request allowance:\n%s", out)
		}
		if !strings.Contains(out, "forbid") && !strings.Contains(out, "protected_edits") && !strings.Contains(out, "not_ready") {
			t.Fatalf("expected refusal mentioning forbid/protected_edits/not_ready, got:\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(dir, ".kogen", "local", "approvals", slug+".json")); !os.IsNotExist(err) {
			t.Fatalf("approval file must not be written")
		}
	})

	t.Run("attack_shape_contract_review_rejects_unnecessary_allowance", func(t *testing.T) {
		t.Parallel()
		slug := "unnecessary-allow"
		declLine := "This change edits protected file extra.cfg: unnecessary edit."
		intentMD := fmt.Sprintf(`# Unnecessary allowance

Slug: %s
Model: not applicable — test
Acceptance:
- .kogen/intents/%s/acceptance.feature
- features/steps/%s__steps.js

Update app.txt.

%s

## Decisions
- Update app.txt. (source: request)

## Tests
- app.txt is updated: scenario in acceptance.feature (scenario)

## Feasibility
- none

## Source comparison
- addressed: updates app.txt.
`, slug, slug, slug, declLine)
		feature := `Feature: Unnecessary allowance
  Scenario: unnecessary-allow: app updated
    Then unnecessary-allow: app says done
`
		steps := `const assert = require('assert');
const fs = require('fs');
const { Then } = require('@cucumber/cucumber');

Then('unnecessary-allow: app says done', function () {
  assert.strictEqual(fs.readFileSync('app.txt', 'utf8').trim(), 'done');
});
`
		var mu sync.Mutex
		inspected := false
		ss := newScriptedServer(t, func(req scriptedRequest) scriptedToolCall {
			mu.Lock()
			defer mu.Unlock()
			switch {
			case hasTool(req, "submit_literal_check"):
				return emptyLiteralCheckCall()
			case hasTool(req, "submit_decision_check"):
				return emptyDecisionCheckCall()
			case hasTool(req, "submit_title_check"):
				return imperativeTitleCheckCall()
			case hasTool(req, "submit_contract_confirmation"):
				return scriptedToolCall{
					name: "submit_contract_confirmation",
					args: map[string]any{
						"verdicts": []any{
							map[string]any{
								"finding": 1,
								"verdict": "confirmed",
								"why":     "extra.cfg is not needed by the request",
							},
						},
					},
				}
			case hasTool(req, "submit_contract_review"):
				return scriptedToolCall{
					name: "submit_contract_review",
					args: map[string]any{
						"findings":          []any{},
						"environment":       []any{},
						"properties":        []any{},
						"invented":          []any{},
						"guarantees":        []any{},
						"failure_modes":     []any{},
						"required_controls": []any{},
						"outside_checkout":  []any{},
						"picture_conflicts": []any{},
						"protected_edits": []any{
							map[string]any{
								"path":  "extra.cfg",
								"quote": declLine,
								"why":   "the request only asks to update app.txt",
							},
						},
					},
				}
			default:
				if !inspected {
					inspected = true
					return scriptedToolCall{name: "read_file", args: map[string]any{"path": "app.txt"}}
				}
				return scriptedToolCall{
					name: "submit",
					args: map[string]any{
						"files": []any{
							map[string]any{"path": ".kogen/intents/" + slug + "/intent.md", "content": intentMD},
							map[string]any{"path": ".kogen/intents/" + slug + "/acceptance.feature", "content": feature},
							map[string]any{"path": "features/steps/" + slug + "__steps.js", "content": steps},
						},
					},
				}
			}
		})

		projYAML := baseAcceptanceYAML("ok", "true", []string{"'extra.cfg'"})
		dir := initE2ERepo(t, projYAML, map[string]string{
			"app.txt":   "todo\n",
			"extra.cfg": "keep\n",
		})
		_, env := setupE2EEnv(t, ss.srv.URL)
		reqFile := writeRequestFile(t, "app.txt says todo.\n\nUpdate app.txt to say done.\n")
		out, code := runKogen(t, bin, dir, env, "intent", "shape", slug, reqFile)
		if code == 0 {
			t.Fatalf("expected shape to reject unnecessary allowance:\n%s", out)
		}
		if !strings.Contains(out, "extra.cfg") {
			t.Fatalf("expected output to mention extra.cfg:\n%s", out)
		}
		if _, err := os.Stat(filepath.Join(dir, ".kogen", "local", "approvals", slug+".json")); !os.IsNotExist(err) {
			t.Fatalf("approval file must not be written")
		}
	})
}
