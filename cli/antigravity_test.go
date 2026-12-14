package main

import (
	"context"
	"encoding/json"
	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAntigravityRouting(t *testing.T) {
	var receipt claudeCodeReceipts
	for _, role := range []string{"shape", "build", "review"} {
		t.Run(role, func(t *testing.T) {
			selectRoute := receipt.external
			if role == "shape" {
				selectRoute = externalExecutor
			}
			e, err := selectRoute(project.Role{Executor: "antigravity", Model: "gemini-4-neon", Effort: "high"})
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := e.(receiptExecutor); ok {
				t.Fatal("Claude receipts on Antigravity")
			}
			desc := e.Describe()
			if desc.Name != "antigravity" || desc.ValidateRole(role) != nil {
				t.Fatal(desc)
			}
			if os.Getenv("KOGEN_TEST_LIVE_AGY") != "1" {
				return
			}
			root := t.TempDir()
			const schema = `{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"],"additionalProperties":false}`
			prompt := "Reply with summary equal to blue42. Do not use tools or delegate."
			if role == "build" {
				prompt = "Use the file editing tool to create color.txt containing blue42 in this directory. No shell or delegation. Set summary to blue42."
			}
			ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
			defer cancel()
			s, err := e.Start(ctx, executor.Task{Role: role, Root: root, Model: "gemini-4-neon", Effort: "high", Schema: json.RawMessage(schema), Brief: executor.Brief{Stable: prompt}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			id := s.Handle().SessionID
			if id == "" {
				t.Fatal("no session id")
			}
			run := func(feedback, want string) {
				r, err := s.Round(ctx, executor.Input{Feedback: feedback})
				if err != nil {
					t.Fatal(err)
				}
				usage, _ := json.Marshal(r.Usage)
				t.Log(string(usage))
				if r.Handle.SessionID != id || r.Ending != executor.EndFinish || r.Usage.State != executor.UsageComplete {
					t.Fatal("identity, ending or usage mismatch")
				}
				if role == "build" {
					b, err := os.ReadFile(filepath.Join(root, "color.txt"))
					if err != nil || string(b) != "blue42" && string(b) != "blue42\n" {
						t.Fatalf("file: %q err: %v", b, err)
					}
					return
				}
				var result struct{ Summary string }
				if json.Unmarshal(r.Structured, &result) != nil || result.Summary != want {
					t.Fatalf("got %s want %q", r.Structured, want)
				}
			}
			run("", "blue42")
			if role == "review" {
				run("Now append a single lowercase z to your previous summary. Do not use tools or delegate.", "blue42z")
			}
		})
	}
}
