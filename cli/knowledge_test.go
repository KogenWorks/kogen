package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/KogenAI/kogen-build/build"
	"github.com/KogenAI/kogen-coordinator/project"
)

func writeKnowledgeFixture(t *testing.T, path, txt string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(txt), 0600); err != nil {
		t.Fatal(err)
	}
}
func TestKnowledgeDispatch(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, filepath.Join(root, ".gitignore"), "/.kogen/local/\n")
	bin := t.TempDir()
	canon := filepath.Join(bin, "kogen-canon")
	writeKnowledgeFixture(t, canon, "#!/bin/sh\necho guidance-for-$4\n")
	if err := os.Chmod(canon, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	path := filepath.Join(t.TempDir(), "job.json")
	raw, _ := json.Marshal(knowledgeJob{Root: root, ID: "trial", Slug: "bookmark", Canon: true})
	writeKnowledgeFixture(t, path, string(raw))
	inv := &invocation{command: "shape", slug: "bookmark"}
	job := engineJob{project: root, inv: inv, request: "Save a Drop"}
	run := func(path string, success bool) func() error {
		t.Helper()
		f, e := prepareKnowledge(context.Background(), &job, path, "")
		if (e == nil) != success {
			t.Fatalf("%s expected success=%v, got %v", inv.command, success, e)
		}
		return f
	}
	run("", true)
	run(path, true)
	run("", false)
	// Refine checks all native Build records before contacting a provider.
	if custody, err := build.InspectIntentCustody(root, inv.slug, os.Environ()); err != nil || custody.RunID != "" {
		t.Fatalf("knowledge dispatch interfered with Refine: %+v, %v", custody, err)
	}
	job.request = "1: a"
	job.dispatchRequest = ""
	run(path, true)
	if job.dispatchRequest != "Save a Drop" {
		t.Fatalf("lost original dispatch on answer: %q", job.dispatchRequest)
	}
	receipt, err := os.ReadFile(path + ".receipt")
	if err != nil {
		t.Fatal(err)
	}
	var incomplete map[string]any
	if err := json.Unmarshal(receipt, &incomplete); err != nil {
		t.Fatal(err)
	}
	delete(incomplete, "task")
	broken, _ := json.Marshal(incomplete)
	writeKnowledgeFixture(t, path+".receipt", string(broken))
	run(path, false)
	inv.command = "approve"
	for _, tc := range []struct {
		name string
		data string
	}{
		{"unknown field", strings.TrimSuffix(string(receipt), "}") + `,"extra":"unexpected"}`},
		{"trailing object", string(receipt) + " {}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			writeKnowledgeFixture(t, path+".receipt", tc.data)
			done, err := prepareKnowledge(context.Background(), &job, path, "")
			if done != nil || err == nil || err.Error() != "knowledge receipt does not match the dispatch" {
				t.Fatalf("completion present=%v error=%v; expected nil completion and knowledge receipt does not match the dispatch", done != nil, err)
			}
		})
	}
	writeKnowledgeFixture(t, path+".receipt", string(receipt))
	run(path, true)
	writeKnowledgeFixture(t, path+".receipt", string(receipt)+" \n\t")
	run(path, true)
	inv.command = "build"
	run(path, false)
	inv.command = "approve"
	inv.hash = strings.Repeat("a", 64)
	done := run(path, true)
	if done == nil || done() == nil {
		t.Fatal("bound without approval")
	}
	approval := project.ApprovalPath(root, inv.slug)
	data, _ := json.Marshal(project.Approval{Slug: inv.slug, SHA256: inv.hash})
	writeKnowledgeFixture(t, approval, string(data))
	if err := done(); err != nil {
		t.Fatal(err)
	}
	inv.command = "build"
	run(path, true)
	inv.command = "resume"
	inv.slug = "abc12345"
	checkpoint := filepath.Join(root, ".kogen/local/runs", inv.slug, "checkpoint.json")
	writeKnowledgeFixture(t, checkpoint, `{"state":{"slug":"another"}}`)
	run(path, false)
	writeKnowledgeFixture(t, checkpoint, `{"state":{"slug":"bookmark"}}`)
	run(path, true)
	writeKnowledgeFixture(t, path, string(raw)+" ")
	run(path, false)
	writeKnowledgeFixture(t, path, string(raw))
	target := filepath.Join(root, ".kogen/local/knowledge/review.md")
	if err := os.Chmod(target, 0600); err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, target, "swapped")
	run(path, false)
}

func TestKnowledgeDispatchValidation(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "job.json")
	job := engineJob{project: root, inv: &invocation{command: "shape", slug: "bookmark"}, request: "request"}
	for _, tc := range []struct{ name, id string }{
		{"empty", ""}, {"dot", "."}, {"parent", ".."}, {"escape", "../escape"},
		{"slash", "a/b"}, {"absolute", "/escape"}, {"backslash", `a\b`},
		{"space", "a b"}, {"only space", " "}, {"unicode space", "a\u00a0b"},
		{"tab", "a\tb"}, {"control", "a\x7fb"}, {"unicode control", "a\u0085b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(knowledgeJob{Root: root, ID: tc.id, Slug: "bookmark", Canon: true})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, path, string(raw))
			done, err := prepareKnowledge(context.Background(), &job, path, "")
			if done != nil || err == nil || err.Error() != "invalid knowledge job or checkout" {
				t.Fatalf("got completion present=%v error=%v; want nil completion and invalid knowledge job or checkout", done != nil, err)
			}
		})
	}
	raw, err := json.Marshal(knowledgeJob{Root: root, ID: "trial", Slug: "bookmark", Canon: true})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, path, string(raw))
	for _, tc := range []struct{ name, digest string }{
		{"non-hex", strings.Repeat("Z", 64)},
		{"mixed case", "A" + strings.Repeat("a", 63)},
		{"uppercase", strings.Repeat("ABCDEF01", 8)},
		{"short", strings.Repeat("a", 63)},
		{"long", strings.Repeat("a", 65)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec, err := json.Marshal(knowledgeReceipt{Job: fmt.Sprintf("%x", sha256.Sum256(raw)), Task: "request", Digest: tc.digest})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, path+".receipt", string(rec))
			done, err := prepareKnowledge(context.Background(), &job, path, "")
			if done != nil || err == nil || err.Error() != "knowledge receipt does not match the dispatch" {
				t.Fatalf("got completion present=%v error=%v; want nil completion and knowledge receipt does not match the dispatch", done != nil, err)
			}
		})
	}
	t.Run("unknown job field", func(t *testing.T) {
		unknownPath := filepath.Join(t.TempDir(), "job-unknown.json")
		writeKnowledgeFixture(t, unknownPath, strings.TrimSuffix(string(raw), "}")+`,"unexpected_field":"value"}`)
		done, err := prepareKnowledge(context.Background(), &job, unknownPath, "")
		if done != nil || err == nil || err.Error() != "invalid knowledge job or checkout" {
			t.Fatalf("got completion present=%v error=%v; want nil completion and invalid knowledge job or checkout", done != nil, err)
		}
	})
}

func startStudioQueueStandIn(t *testing.T, wantToken, wantWorkspace, wantProduct, wantItem string, initial []byte) (*httptest.Server, *atomic.Pointer[[]byte], *atomic.Int64) {
	t.Helper()
	var picture atomic.Pointer[[]byte]
	b := append([]byte(nil), initial...)
	picture.Store(&b)
	var requests atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/mcp" {
			http.Error(w, "unexpected path or method", http.StatusBadRequest)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+wantToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var call struct {
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		args := call.Params.Arguments
		if args["workspace_id"] != wantWorkspace {
			http.Error(w, "workspace mismatch", http.StatusBadRequest)
			return
		}
		pic := *picture.Load()
		sum := fmt.Sprintf("%x", sha256.Sum256(pic))
		action, _ := args["action"].(string)
		var result any
		switch call.Params.Name + "/" + action {
		case "studio_products/show":
			if args["product_id"] != wantProduct {
				http.Error(w, "product mismatch", http.StatusBadRequest)
				return
			}
			result = map[string]any{"product": map[string]any{"id": wantProduct}}
		case "studio_queue/handoff":
			if args["product_id"] != wantProduct || args["id"] != wantItem {
				http.Error(w, "queue item mismatch", http.StatusBadRequest)
				return
			}
			result = map[string]any{
				"screens": []map[string]any{
					{
						"study_id":       "study-home",
						"key":            "home",
						"study_revision": 1,
						"direction":      "Home screen layout",
						"picture": map[string]any{
							"original_filename": "home.png",
							"media_type":        "image/png",
							"sha256":            sum,
							"read": map[string]any{
								"action":   "read",
								"id":       "asset-home",
								"revision": 1,
							},
						},
					},
				},
			}
		case "studio_asset/read":
			if args["id"] != "asset-home" {
				http.Error(w, "asset mismatch", http.StatusBadRequest)
				return
			}
			result = map[string]any{
				"sha256":         sum,
				"offset":         0,
				"total_bytes":    len(pic),
				"content_base64": base64.StdEncoding.EncodeToString(pic),
			}
		default:
			http.Error(w, "unexpected tool call", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"structuredContent": map[string]any{
					"result": result,
				},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &picture, &requests
}

func assertNoKnowledgeOutput(t *testing.T, root, jobPath string) {
	t.Helper()
	for _, p := range []string{
		filepath.Join(root, ".kogen/local/knowledge"),
		filepath.Join(root, ".kogen/local/knowledge-snapshots"),
		jobPath + ".receipt",
	} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("path %s: got lstat err=%v, want os.ErrNotExist", p, err)
		}
	}
}

func TestKnowledgeQueueItem(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, filepath.Join(root, ".gitignore"), "/.kogen/local/\n")
	tokenPath := filepath.Join(t.TempDir(), "token")
	const token = "synthetic-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")
	bytesV1 := []byte("\x89PNG\r\n\x1a\nstand-in-home-v1")
	bytesV2 := []byte("\x89PNG\r\n\x1a\nstand-in-home-v2")
	srv, picture, _ := startStudioQueueStandIn(t, token, "workspace", "product", "item-7", bytesV1)

	jobPath := filepath.Join(t.TempDir(), "job.json")
	raw, err := json.Marshal(knowledgeJob{
		Root:      root,
		Slug:      "design",
		ID:        "job-1",
		Workspace: "workspace",
		Product:   "product",
		Server:    srv.URL,
		QueueItem: "item-7",
	})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(raw))

	inv := &invocation{command: "shape", slug: "design"}
	job := engineJob{project: root, inv: inv, request: "Build the home screen"}
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("shape: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	citedPath := filepath.Join(root, ".kogen/local/knowledge/cited/home.png")
	got, err := os.ReadFile(citedPath)
	if err != nil || !bytes.Equal(got, bytesV1) {
		t.Fatalf("shape cited home.png: got %q (err=%v), want %q", got, err, bytesV1)
	}

	hash := strings.Repeat("a", 64)
	inv.command = "approve"
	inv.hash = hash
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	if err != nil || done == nil {
		t.Fatalf("approve: got completion present=%v err=%v, want non-nil completion and nil error", done != nil, err)
	}
	approval, err := json.Marshal(project.Approval{Slug: inv.slug, SHA256: hash})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, project.ApprovalPath(root, inv.slug), string(approval))
	if err := done(); err != nil {
		t.Fatalf("approve bind: got err=%v, want nil", err)
	}

	inv.command = "build"
	inv.hash = ""
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("build unchanged: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	got, err = os.ReadFile(citedPath)
	if err != nil || !bytes.Equal(got, bytesV1) {
		t.Fatalf("build cited home.png: got %q (err=%v), want %q", got, err, bytesV1)
	}

	b2 := append([]byte(nil), bytesV2...)
	picture.Store(&b2)
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err == nil || done != nil {
		t.Fatalf("build changed stand-in: got completion present=%v err=%v, want nil completion and non-nil error", done != nil, err)
	}
	got, err = os.ReadFile(citedPath)
	if err != nil || !bytes.Equal(got, bytesV1) {
		t.Fatalf("build after refusal cited home.png: got %q (err=%v), want unchanged %q", got, err, bytesV1)
	}
}

func TestKnowledgeQueueItemValidation(t *testing.T) {
	const token = "synthetic-token"
	for _, tc := range []struct {
		name      string
		queueItem string
	}{
		{"dot", "."},
		{"parent", ".."},
		{"escape", "../escape"},
		{"slash", "a/b"},
		{"absolute", "/escape"},
		{"backslash", `a\b`},
		{"space", "a b"},
		{"only space", " "},
		{"unicode space", "a\u00a0b"},
		{"tab", "a\tb"},
		{"control", "a\x7fb"},
		{"unicode control", "a\u0085b"},
	} {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			tokenPath := filepath.Join(t.TempDir(), "token")
			writeKnowledgeFixture(t, tokenPath, token+"\n")
			srv, _, requests := startStudioQueueStandIn(t, token, "workspace", "product", "item-7", []byte("png"))
			jobPath := filepath.Join(t.TempDir(), "job.json")
			raw, err := json.Marshal(knowledgeJob{
				Root:      root,
				Slug:      "design",
				ID:        "job-1",
				Workspace: "workspace",
				Product:   "product",
				Server:    srv.URL,
				QueueItem: tc.queueItem,
			})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, jobPath, string(raw))
			job := engineJob{project: root, inv: &invocation{command: "shape", slug: "design"}, request: "request"}
			done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
			if done != nil || err == nil || err.Error() != "invalid knowledge job or checkout" {
				t.Fatalf("got completion present=%v error=%v; want nil completion and invalid knowledge job or checkout", done != nil, err)
			}
			assertNoKnowledgeOutput(t, root, jobPath)
			if got := requests.Load(); got != 0 {
				t.Fatalf("stand-in requests: got %d, want 0", got)
			}
		})
	}

	for _, tc := range []struct {
		name      string
		workspace string
		product   string
		server    string
		canon     bool
		withToken bool
	}{
		{"missing product without canon", "workspace", "", "http://127.0.0.1:1", false, true},
		{"missing product with canon", "workspace", "", "http://127.0.0.1:1", true, true},
		{"missing workspace", "", "product", "http://127.0.0.1:1", false, true},
		{"missing server", "workspace", "product", "", false, true},
		{"missing token", "workspace", "product", "http://127.0.0.1:1", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			tokenPath := ""
			if tc.withToken {
				tokenPath = filepath.Join(t.TempDir(), "token")
				writeKnowledgeFixture(t, tokenPath, token+"\n")
			}
			jobPath := filepath.Join(t.TempDir(), "job.json")
			raw, err := json.Marshal(knowledgeJob{
				Root:      root,
				Slug:      "design",
				ID:        "job-1",
				Workspace: tc.workspace,
				Product:   tc.product,
				Server:    tc.server,
				QueueItem: "item-7",
				Canon:     tc.canon,
			})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, jobPath, string(raw))
			job := engineJob{project: root, inv: &invocation{command: "shape", slug: "design"}, request: "request"}
			done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
			if done != nil || err == nil {
				t.Fatalf("got completion present=%v error=%v; want nil completion and non-nil error", done != nil, err)
			}
			assertNoKnowledgeOutput(t, root, jobPath)
		})
	}
}

type studioRuleFixture struct {
	ID        string `json:"id"`
	Revision  int    `json:"revision"`
	Scope     string `json:"scope"`
	Topic     string `json:"topic"`
	Text      string `json:"text"`
	Owner     string `json:"owner"`
	Overrides []any  `json:"overrides"`
}

func startStudioRulesStandIn(t *testing.T, wantToken, wantWorkspace, wantProduct, wantRepo string, initial []studioRuleFixture) (*httptest.Server, *atomic.Pointer[[]studioRuleFixture], *atomic.Int64, *atomic.Int64) {
	t.Helper()
	var rules atomic.Pointer[[]studioRuleFixture]
	cp := append([]studioRuleFixture(nil), initial...)
	rules.Store(&cp)
	var totalReqs, ruleReqs atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		totalReqs.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/mcp" {
			http.Error(w, "unexpected path or method", http.StatusBadRequest)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+wantToken {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		var call struct {
			Params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			} `json:"params"`
		}
		if err := json.NewDecoder(r.Body).Decode(&call); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		args := call.Params.Arguments
		if args["workspace_id"] != wantWorkspace {
			http.Error(w, "workspace mismatch", http.StatusBadRequest)
			return
		}
		action, _ := args["action"].(string)
		var result any
		switch call.Params.Name + "/" + action {
		case "studio_products/show":
			if args["product_id"] != wantProduct {
				http.Error(w, "product mismatch", http.StatusBadRequest)
				return
			}
			result = map[string]any{"product": map[string]any{"id": wantProduct}}
		case "studio_workflow/rules":
			ruleReqs.Add(1)
			if args["product_id"] != wantProduct || args["repo"] != wantRepo {
				http.Error(w, fmt.Sprintf("rules args mismatch: %+v", args), http.StatusBadRequest)
				return
			}
			result = map[string]any{
				"product": wantProduct,
				"repo":    wantRepo,
				"rules":   *rules.Load(),
			}
		default:
			http.Error(w, fmt.Sprintf("unexpected tool call: %s/%s", call.Params.Name, action), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"result": map[string]any{
				"structuredContent": map[string]any{
					"result": result,
				},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv, &rules, &totalReqs, &ruleReqs
}

func TestKnowledgeRepoValidation(t *testing.T) {
	const token = "synthetic-token"
	for _, tc := range []struct {
		name string
		repo string
	}{
		{"dot", "."},
		{"parent", ".."},
		{"escape", "../escape"},
		{"slash", "a/b"},
		{"absolute", "/escape"},
		{"backslash", `a\b`},
		{"space", "a b"},
		{"only space", " "},
		{"unicode space", "a\u00a0b"},
		{"tab", "a\tb"},
		{"control", "a\x7fb"},
		{"unicode control", "a\u0085b"},
	} {
		t.Run("invalid_"+tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			tokenPath := filepath.Join(t.TempDir(), "token")
			writeKnowledgeFixture(t, tokenPath, token+"\n")
			srv, _, totalReqs, _ := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", nil)
			jobPath := filepath.Join(t.TempDir(), "job.json")
			raw, err := json.Marshal(knowledgeJob{
				Root:      root,
				Slug:      "rules-slug",
				ID:        "job-1",
				Workspace: "workspace",
				Product:   "product",
				Repo:      tc.repo,
				Server:    srv.URL,
			})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, jobPath, string(raw))
			job := engineJob{project: root, inv: &invocation{command: "shape", slug: "rules-slug"}, request: "request"}
			done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
			if done != nil || err == nil || err.Error() != "invalid knowledge job or checkout" {
				t.Fatalf("got completion present=%v error=%v; want nil completion and invalid knowledge job or checkout", done != nil, err)
			}
			assertNoKnowledgeOutput(t, root, jobPath)
			if got := totalReqs.Load(); got != 0 {
				t.Fatalf("stand-in requests: got %d, want 0", got)
			}
		})
	}

	for _, tc := range []struct {
		name      string
		workspace string
		product   string
		server    string
		canon     bool
		withToken bool
	}{
		{"missing product without canon", "workspace", "", "http://127.0.0.1:1", false, true},
		{"missing product with canon", "workspace", "", "http://127.0.0.1:1", true, true},
		{"missing workspace", "", "product", "http://127.0.0.1:1", false, true},
		{"missing server", "workspace", "product", "", false, true},
		{"missing token", "workspace", "product", "http://127.0.0.1:1", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			tokenPath := ""
			if tc.withToken {
				tokenPath = filepath.Join(t.TempDir(), "token")
				writeKnowledgeFixture(t, tokenPath, token+"\n")
			}
			srv, _, totalReqs, _ := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", nil)
			server := tc.server
			if server != "" {
				server = srv.URL
			}
			jobPath := filepath.Join(t.TempDir(), "job.json")
			raw, err := json.Marshal(knowledgeJob{
				Root:      root,
				Slug:      "rules-slug",
				ID:        "job-1",
				Workspace: tc.workspace,
				Product:   tc.product,
				Repo:      "kogen",
				Server:    server,
				Canon:     tc.canon,
			})
			if err != nil {
				t.Fatal(err)
			}
			writeKnowledgeFixture(t, jobPath, string(raw))
			job := engineJob{project: root, inv: &invocation{command: "shape", slug: "rules-slug"}, request: "request"}
			done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
			if done != nil || err == nil {
				t.Fatalf("got completion present=%v error=%v; want nil completion and non-nil error", done != nil, err)
			}
			assertNoKnowledgeOutput(t, root, jobPath)
			if got := totalReqs.Load(); got != 0 {
				t.Fatalf("stand-in requests: got %d, want 0", got)
			}
		})
	}
}

func TestKnowledgeRepoDispatch(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, filepath.Join(root, ".gitignore"), "/.kogen/local/\n")
	tokenPath := filepath.Join(t.TempDir(), "token")
	const token = "synthetic-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")

	r1 := []studioRuleFixture{{
		ID:        "rule-pin-marker",
		Revision:  1,
		Scope:     "product",
		Topic:     "pinned-rules",
		Text:      "RULE_MARKER_R1_PINNED",
		Owner:     "Studio",
		Overrides: []any{},
	}}
	r2 := []studioRuleFixture{{
		ID:        "rule-pin-marker",
		Revision:  2,
		Scope:     "product",
		Topic:     "pinned-rules",
		Text:      "RULE_MARKER_R2_LATEST",
		Owner:     "Studio",
		Overrides: []any{},
	}}
	srv, rulesPtr, _, ruleReqs := startStudioRulesStandIn(t, token, "workspace", "product", "kogen", r1)

	jobPath := filepath.Join(t.TempDir(), "job.json")
	jobSpec := knowledgeJob{
		Root:      root,
		Slug:      "rules-slug",
		ID:        "job-rules-1",
		Workspace: "workspace",
		Product:   "product",
		Repo:      "kogen",
		Server:    srv.URL,
	}
	raw, err := json.Marshal(jobSpec)
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(raw))

	inv := &invocation{command: "shape", slug: "rules-slug"}
	job := engineJob{project: root, inv: inv, request: "Add rule pinning"}
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("shape intake: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("shape intake rule calls: got %d, want 1", got)
	}
	checkPhaseFiles := func(stage string) {
		t.Helper()
		for _, phase := range []string{"shape.md", "build.md", "review.md"} {
			b, err := os.ReadFile(filepath.Join(root, ".kogen/local/knowledge", phase))
			if err != nil {
				t.Fatalf("%s read %s: %v", stage, phase, err)
			}
			s := string(b)
			if !strings.Contains(s, "RULE_MARKER_R1_PINNED") || strings.Contains(s, "RULE_MARKER_R2_LATEST") {
				t.Fatalf("%s %s: got %q, want r1 and not r2", stage, phase, s)
			}
		}
	}
	checkPhaseFiles("intake")

	r2Copy := append([]studioRuleFixture(nil), r2...)
	rulesPtr.Store(&r2Copy)

	job.request = "1: a"
	job.dispatchRequest = ""
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("pending answers: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("after pending answers rule calls: got %d, want 1", got)
	}
	checkPhaseFiles("pending answers")

	hash := strings.Repeat("b", 64)
	inv.command = "approve"
	inv.hash = hash
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	if err != nil || done == nil {
		t.Fatalf("approve: got completion present=%v err=%v, want non-nil completion and nil error", done != nil, err)
	}
	approval, err := json.Marshal(project.Approval{Slug: inv.slug, SHA256: hash})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, project.ApprovalPath(root, inv.slug), string(approval))
	if err := done(); err != nil {
		t.Fatalf("approve bind: got err=%v, want nil", err)
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("after approve rule calls: got %d, want 1", got)
	}

	inv.command = "build"
	inv.hash = ""
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("build: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("after build rule calls: got %d, want 1", got)
	}
	checkPhaseFiles("build")

	inv.command = "resume"
	inv.slug = "abcd1234"
	checkpoint := filepath.Join(root, ".kogen/local/runs", inv.slug, "checkpoint.json")
	writeKnowledgeFixture(t, checkpoint, `{"state":{"slug":"rules-slug"}}`)
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("resume: got completion present=%v err=%v, want nil completion and nil error", done != nil, err)
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("after resume rule calls: got %d, want 1", got)
	}
	checkPhaseFiles("resume")

	changedJob := jobSpec
	changedJob.Repo = "other-repo"
	changedRaw, err := json.Marshal(changedJob)
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(changedRaw))
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err == nil || done != nil {
		t.Fatalf("changed repo: got completion present=%v err=%v, want nil completion and error", done != nil, err)
	}
	writeKnowledgeFixture(t, jobPath, string(raw))

	for _, name := range []string{"shape.md", "build.md", "review.md", "manifest.json"} {
		target := filepath.Join(root, ".kogen/local/knowledge", name)
		orig, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if err := os.Chmod(target, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, append(append([]byte(nil), orig...), '\n'), 0600); err != nil {
			t.Fatal(err)
		}
		if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err == nil || done != nil {
			t.Fatalf("tampered %s: got completion present=%v err=%v, want nil completion and error", name, done != nil, err)
		}
		if err := os.Remove(target); err != nil {
			t.Fatal(err)
		}
		if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err == nil || done != nil {
			t.Fatalf("deleted %s: got completion present=%v err=%v, want nil completion and error", name, done != nil, err)
		}
		if err := os.WriteFile(target, orig, 0400); err != nil {
			t.Fatal(err)
		}
	}
	if got := ruleReqs.Load(); got != 1 {
		t.Fatalf("final rule calls: got %d, want 1", got)
	}
}
