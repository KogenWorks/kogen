package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestAcceptanceKnowledgeQueueItem(t *testing.T) {
	args := flag.Args()
	if len(args) < 2 {
		t.Fatalf("TestAcceptanceKnowledgeQueueItem: got %d arguments, want mode and parameters", len(args))
	}
	switch args[0] {
	case "shape-queue-item":
		if len(args) != 3 {
			t.Fatalf("shape-queue-item: got %d args, want 3", len(args))
		}
		observeShapeQueueItem(t, args[1], args[2])
	case "invalid-queue-item":
		if len(args) != 3 {
			t.Fatalf("invalid-queue-item: got %d args, want 3", len(args))
		}
		var rows []string
		if err := json.Unmarshal([]byte(args[2]), &rows); err != nil || len(rows) == 0 {
			t.Fatalf("invalid-queue-item: got %d rows and err %v, want non-empty JSON string array", len(rows), err)
		}
		for _, row := range rows {
			t.Run(fmt.Sprintf("invalid_%q", row), func(t *testing.T) {
				observeInvalidQueueItem(t, row, args[1])
			})
		}
	case "no-product":
		if len(args) != 2 {
			t.Fatalf("no-product: got %d args, want 2", len(args))
		}
		for _, canon := range []bool{false, true} {
			t.Run(fmt.Sprintf("canon_%v", canon), func(t *testing.T) {
				observeQueueItemNoProduct(t, args[1], canon)
			})
		}
	case "build-queue-item":
		if len(args) != 3 {
			t.Fatalf("build-queue-item: got %d args, want 3", len(args))
		}
		observeBuildQueueItem(t, args[1], args[2])
	case "without-queue-item":
		if len(args) != 3 {
			t.Fatalf("without-queue-item: got %d args, want 3", len(args))
		}
		observeWithoutQueueItem(t, args[1], args[2])
	default:
		t.Fatalf("TestAcceptanceKnowledgeQueueItem: unknown mode %q", args[0])
	}
}

func newQueueItemCheckout(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "-q", root).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	writeKnowledgeFixture(t, filepath.Join(root, ".gitignore"), "/.kogen/local/\n")
	bin := t.TempDir()
	canon := filepath.Join(bin, "kogen-canon")
	writeKnowledgeFixture(t, canon, "#!/bin/sh\necho guidance-for-$4\n")
	if err := os.Chmod(canon, 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return root, filepath.Join(t.TempDir(), "token")
}

type queueStandIn struct {
	server   *httptest.Server
	picture  atomic.Pointer[[]byte]
	requests atomic.Int64
}

func newQueueStandIn(t *testing.T, wantToken, wantWorkspace, wantProduct, wantItem string, initial []byte) *queueStandIn {
	t.Helper()
	s := &queueStandIn{}
	b := append([]byte(nil), initial...)
	s.picture.Store(&b)
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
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
		pic := *s.picture.Load()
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
	t.Cleanup(s.server.Close)
	return s
}

func writeRawJob(t *testing.T, fields map[string]any) string {
	t.Helper()
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	jobPath := filepath.Join(t.TempDir(), "job.json")
	writeKnowledgeFixture(t, jobPath, string(raw))
	return jobPath
}

func assertNoKnowledgeWritten(t *testing.T, root, jobPath string) {
	t.Helper()
	for _, p := range []string{
		filepath.Join(root, ".kogen/local/knowledge"),
		filepath.Join(root, ".kogen/local/knowledge-snapshots"),
		jobPath + ".receipt",
	} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("queue_item observation mismatch: expected %s to not exist, got lstat err=%v", p, err)
		}
	}
}

func observeShapeQueueItem(t *testing.T, queueItem, expectedRelPath string) {
	root, tokenPath := newQueueItemCheckout(t)
	wantBytes := []byte("\x89PNG\r\n\x1a\nstand-in-home-v1")
	const token = "synthetic-standin-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")
	standIn := newQueueStandIn(t, token, "workspace", "product", queueItem, wantBytes)
	jobPath := writeRawJob(t, map[string]any{
		"root":       root,
		"slug":       "design",
		"id":         "job-1",
		"workspace":  "workspace",
		"product":    "product",
		"server":     standIn.server.URL,
		"queue_item": queueItem,
	})
	job := engineJob{project: root, inv: &invocation{command: "shape", slug: "design"}, request: "Build the home screen"}
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	if err != nil || done != nil {
		t.Fatalf("queue_item observation mismatch: shape prepareKnowledge got error %q and completion present=%v, want nil error and nil completion", err, done != nil)
	}
	got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(expectedRelPath)))
	if err != nil {
		t.Fatalf("queue_item observation mismatch: read %s: %v", expectedRelPath, err)
	}
	if !bytes.Equal(got, wantBytes) {
		t.Fatalf("queue_item observation mismatch: %s bytes got %q, want %q", expectedRelPath, got, wantBytes)
	}
	if _, err := os.Stat(jobPath + ".receipt"); err != nil {
		t.Fatalf("queue_item observation mismatch: receipt missing: %v", err)
	}
}

func observeInvalidQueueItem(t *testing.T, jsonRow, wantErr string) {
	var queueItem string
	if err := json.Unmarshal([]byte(jsonRow), &queueItem); err != nil {
		t.Fatal(err)
	}
	root, tokenPath := newQueueItemCheckout(t)
	const token = "synthetic-standin-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")
	standIn := newQueueStandIn(t, token, "workspace", "product", "item-7", []byte("\x89PNG\r\n\x1a\nstand-in-home-v1"))
	jobPath := writeRawJob(t, map[string]any{
		"root":       root,
		"slug":       "design",
		"id":         "job-1",
		"workspace":  "workspace",
		"product":    "product",
		"server":     standIn.server.URL,
		"queue_item": queueItem,
	})
	job := engineJob{project: root, inv: &invocation{command: "shape", slug: "design"}, request: "Build the home screen"}
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	got := ""
	if err != nil {
		got = err.Error()
	}
	if got != wantErr || done != nil {
		t.Fatalf("queue_item observation mismatch: invalid queue_item %q got error %q and completion present=%v, want error %q and nil completion", queueItem, got, done != nil, wantErr)
	}
	assertNoKnowledgeWritten(t, root, jobPath)
	if n := standIn.requests.Load(); n != 0 {
		t.Fatalf("queue_item observation mismatch: stand-in received %d requests for invalid queue_item %q, want 0", n, queueItem)
	}
}

func observeQueueItemNoProduct(t *testing.T, queueItem string, canon bool) {
	root, tokenPath := newQueueItemCheckout(t)
	const token = "synthetic-standin-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")
	standIn := newQueueStandIn(t, token, "workspace", "product", queueItem, []byte("\x89PNG\r\n\x1a\nstand-in-home-v1"))
	jobPath := writeRawJob(t, map[string]any{
		"root":       root,
		"slug":       "design",
		"id":         "job-1",
		"workspace":  "workspace",
		"server":     standIn.server.URL,
		"queue_item": queueItem,
		"canon":      canon,
	})
	job := engineJob{project: root, inv: &invocation{command: "shape", slug: "design"}, request: "Build the home screen"}
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	if err == nil || done != nil {
		t.Fatalf("queue_item observation mismatch: queue_item without product (canon=%v) got error %v and completion present=%v, want non-nil error and nil completion", canon, err, done != nil)
	}
	assertNoKnowledgeWritten(t, root, jobPath)
}

func observeBuildQueueItem(t *testing.T, queueItem, expectedRelPath string) {
	root, tokenPath := newQueueItemCheckout(t)
	bytesV1 := []byte("\x89PNG\r\n\x1a\nstand-in-home-v1")
	bytesV2 := []byte("\x89PNG\r\n\x1a\nstand-in-home-v2-changed")
	const token = "synthetic-standin-token"
	writeKnowledgeFixture(t, tokenPath, token+"\n")
	standIn := newQueueStandIn(t, token, "workspace", "product", queueItem, bytesV1)
	jobPath := writeRawJob(t, map[string]any{
		"root":       root,
		"slug":       "design",
		"id":         "job-1",
		"workspace":  "workspace",
		"product":    "product",
		"server":     standIn.server.URL,
		"queue_item": queueItem,
	})
	inv := &invocation{command: "shape", slug: "design"}
	job := engineJob{project: root, inv: inv, request: "Build the home screen"}
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("queue_item observation mismatch: shape seed got error %q and completion present=%v, want nil", err, done != nil)
	}

	hash := strings.Repeat("a", 64)
	inv.command = "approve"
	inv.hash = hash
	done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath)
	if err != nil || done == nil {
		t.Fatalf("queue_item observation mismatch: approve got error %q and completion present=%v, want nil error and non-nil completion", err, done != nil)
	}
	approval, err := json.Marshal(project.Approval{Slug: inv.slug, SHA256: hash})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, project.ApprovalPath(root, inv.slug), string(approval))
	if err := done(); err != nil {
		t.Fatalf("queue_item observation mismatch: approve binding failed: %v", err)
	}

	inv.command = "build"
	inv.hash = ""
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err != nil || done != nil {
		t.Fatalf("queue_item observation mismatch: build with unchanged stand-in got error %q and completion present=%v, want nil", err, done != nil)
	}
	fullPath := filepath.Join(root, filepath.FromSlash(expectedRelPath))
	got, err := os.ReadFile(fullPath)
	if err != nil || !bytes.Equal(got, bytesV1) {
		t.Fatalf("queue_item observation mismatch: after build %s got %q (err=%v), want %q", expectedRelPath, got, err, bytesV1)
	}

	b2 := append([]byte(nil), bytesV2...)
	standIn.picture.Store(&b2)
	if done, err := prepareKnowledge(context.Background(), &job, jobPath, tokenPath); err == nil || done != nil {
		t.Fatalf("queue_item observation mismatch: build with changed stand-in bytes got error %v and completion present=%v, want non-nil error and nil completion", err, done != nil)
	}
	gotAfter, err := os.ReadFile(fullPath)
	if err != nil || !bytes.Equal(gotAfter, bytesV1) {
		t.Fatalf("queue_item observation mismatch: after refused build %s got %q (err=%v), want unchanged %q", expectedRelPath, gotAfter, err, bytesV1)
	}
}

func observeWithoutQueueItem(t *testing.T, unknownField, wantUnknownErr string) {
	t.Run("without", func(t *testing.T) {
		root, _ := newQueueItemCheckout(t)
		jobPath := writeRawJob(t, map[string]any{
			"root":  root,
			"slug":  "bookmark",
			"id":    "job-plain",
			"canon": true,
		})
		job := engineJob{project: root, inv: &invocation{command: "shape", slug: "bookmark"}, request: "Save a Drop"}
		done, err := prepareKnowledge(context.Background(), &job, jobPath, "")
		if err != nil || done != nil {
			t.Fatalf("queue_item observation mismatch: job without queue_item got error %q and completion present=%v, want nil", err, done != nil)
		}
		if _, err := os.Stat(filepath.Join(root, ".kogen/local/knowledge/shape.md")); err != nil {
			t.Fatalf("queue_item observation mismatch: shape.md missing for job without queue_item: %v", err)
		}
	})
	t.Run("unknown_field", func(t *testing.T) {
		root, _ := newQueueItemCheckout(t)
		jobPath := writeRawJob(t, map[string]any{
			"root":       root,
			"slug":       "bookmark",
			"id":         "job-unknown",
			"canon":      true,
			unknownField: "unexpected",
		})
		job := engineJob{project: root, inv: &invocation{command: "shape", slug: "bookmark"}, request: "Save a Drop"}
		done, err := prepareKnowledge(context.Background(), &job, jobPath, "")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != wantUnknownErr || done != nil {
			t.Fatalf("queue_item observation mismatch: unknown field %q got error %q and completion present=%v, want error %q and nil completion", unknownField, got, done != nil, wantUnknownErr)
		}
		assertNoKnowledgeWritten(t, root, jobPath)
	})
}
