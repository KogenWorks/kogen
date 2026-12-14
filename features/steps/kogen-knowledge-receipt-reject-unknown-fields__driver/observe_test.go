package main

import (
	"context"
	"encoding/json"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestReproKnowledgeReceiptValidation(t *testing.T) {
	args := flag.Args()
	if len(args) != 4 {
		t.Fatalf("TestReproKnowledgeReceiptValidation: got %d fixture arguments, want four", len(args))
	}
	command, mutation, payload, want := args[0], args[1], args[2], args[3]
	ctx := context.Background()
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

	slug := "bookmark"
	jobPath := filepath.Join(t.TempDir(), "job.json")
	receiptPath := jobPath + ".receipt"
	raw, err := json.Marshal(knowledgeJob{Root: root, ID: "trial", Slug: slug, Canon: true})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(raw))
	inv := &invocation{command: "shape", slug: slug}
	job := engineJob{project: root, inv: inv, request: "Save a Drop"}
	if _, err := prepareKnowledge(ctx, &job, jobPath, ""); err != nil {
		t.Fatalf("seed dispatch: %v", err)
	}

	inv.command = command
	switch inv.command {
	case "approve":
	case "build", "resume":
		data, err := os.ReadFile(receiptPath)
		if err != nil {
			t.Fatal(err)
		}
		var rec knowledgeReceipt
		if err := json.Unmarshal(data, &rec); err != nil {
			t.Fatal(err)
		}
		hash := strings.Repeat("a", 64)
		approval, err := json.Marshal(project.Approval{Slug: slug, SHA256: hash})
		if err != nil {
			t.Fatal(err)
		}
		writeKnowledgeFixture(t, project.ApprovalPath(root, slug), string(approval))
		rec.Approval = hash
		if err := rec.save(receiptPath); err != nil {
			t.Fatal(err)
		}
		if inv.command == "resume" {
			inv.slug = "abc12345"
			writeKnowledgeFixture(t, filepath.Join(root, ".kogen/local/runs", inv.slug, "checkpoint.json"), `{"state":{"slug":"bookmark"}}`)
		}
	default:
		t.Fatalf("unexpected fixture command %q", inv.command)
	}

	if mutation != "" {
		data, err := os.ReadFile(receiptPath)
		if err != nil {
			t.Fatal(err)
		}
		receipt := string(data)
		switch mutation {
		case "member":
			prefix, ok := strings.CutSuffix(receipt, "}")
			if !ok {
				t.Fatal("saved receipt did not end in a closing brace")
			}
			receipt = prefix + "," + payload + "}"
		case "suffix":
			receipt += "\n" + payload
		default:
			t.Fatalf("unexpected fixture mutation %q", mutation)
		}
		writeKnowledgeFixture(t, receiptPath, receipt)
	}

	_, err = prepareKnowledge(ctx, &job, jobPath, "")
	got := ""
	if err != nil {
		got = err.Error()
	}
	if got != want || (want == "" && err != nil) {
		t.Errorf("TestReproKnowledgeReceiptValidation: receipt outcome mismatch: got %q, want %q", got, want)
	}
}
