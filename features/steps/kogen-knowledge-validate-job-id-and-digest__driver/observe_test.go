package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestAcceptanceKnowledgeJobAndReceipt(t *testing.T) {
	args := flag.Args()
	if len(args) != 3 {
		t.Fatalf("got %d observer arguments, want kind, expected error and JSON rows", len(args))
	}
	kind, want := args[0], args[1]
	var rows []string
	if err := json.Unmarshal([]byte(args[2]), &rows); err != nil || len(rows) == 0 {
		t.Fatalf("got %d rows and error %v, want at least one valid row", len(rows), err)
	}
	for _, row := range rows {
		t.Run(fmt.Sprintf("%s_%q", kind, row), func(t *testing.T) {
			observeKnowledgeContract(t, kind, row, want)
		})
	}
}

func observeKnowledgeContract(t *testing.T, kind, row, want string) {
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

	const task = "Save a Drop"
	id := "job1"
	switch kind {
	case "id", "valid":
		if err := json.Unmarshal([]byte(row), &id); err != nil {
			t.Fatal(err)
		}
	case "receipt":
	default:
		t.Fatalf("got fixture kind %q, want id, receipt or valid", kind)
	}
	job := engineJob{project: root, inv: &invocation{command: "shape", slug: "bookmark"}, request: task}
	jobPath := filepath.Join(t.TempDir(), "job.json")
	data, err := json.Marshal(knowledgeJob{Root: root, ID: id, Slug: job.inv.slug, Canon: true})
	if err != nil {
		t.Fatal(err)
	}
	writeKnowledgeFixture(t, jobPath, string(data))
	if kind == "receipt" {
		rec := knowledgeReceipt{Job: fmt.Sprintf("%x", sha256.Sum256(data)), Task: task, Digest: row}
		if err := rec.save(jobPath + ".receipt"); err != nil {
			t.Fatal(err)
		}
	}

	check := func(stage, expected string) {
		t.Helper()
		done, err := prepareKnowledge(context.Background(), &job, jobPath, "")
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != expected || done != nil || (expected == "" && err != nil) {
			t.Fatalf("%s prepareKnowledge result: got error %q and completion present=%v, want error %q and nil completion", stage, got, done != nil, expected)
		}
	}
	check("initial", want)
	if kind == "valid" {
		job.request = "1: a"
		job.dispatchRequest = ""
		check("follow-up", "")
		if job.dispatchRequest != task {
			t.Fatalf("restored dispatch request: got %q, want %q", job.dispatchRequest, task)
		}
	}
}
