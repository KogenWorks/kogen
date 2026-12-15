package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
}
