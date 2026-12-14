package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInspectBuilderResumeAdvice(t *testing.T) {
	for _, tc := range []struct{ name, executor, stage, status string }{
		{"antigravity", "antigravity", "builder_verify", "unsupported"},
		{"claude", "claude-code", "builder", "unsupported"},
		{"native", "", "builder", "potentially_available"},
		{"review", "antigravity", "review_verify", "potentially_available"},
		{"usage", "claude-code", "builder_usage_limit", "potentially_available"},
		{"commit", "antigravity", "commit_failed", "potentially_available"},
		{"unknown checkpoint", "antigravity", "", "requires_validation"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := factProject(t)
			root := c["root"].(string)
			const id = "0c1e86a1"
			run := filepath.Join(root, ".kogen/local/runs", id)
			if err := os.MkdirAll(run, 0700); err != nil {
				t.Fatal(err)
			}
			state := object{"continuation": object{"stage": tc.stage}}
			facts := object{"run_id": id, "checkout_id": c["id"], "slug": "fixture", "state": "no_progress", "phase": "building", "resume_status": "potentially_available",
				"blockers":  []any{object{"reason": "no_progress", "paths": []any{"first failure: make-ci", "No further verification or model request was made. Fix the named failure by hand, or `kogen intent resume " + id + "` to verify again and give the builder the feedback again."}}},
				"locations": object{}, "verification": []any{}, "reviews": []any{}, "root_run": id, "resumed_from": nil, "verification_pass": nil, "reason": "no_progress", "commit": nil, "evidence_truncated": false}
			if tc.executor != "" {
				state["executor"] = object{"name": tc.executor}
				facts["executors"] = object{"build": state["executor"]}
			}
			write := func(path string, value any) string {
				t.Helper()
				b, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, b, 0600); err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			path := filepath.Join(root, ".kogen/local/facts", id+".json")
			original := write(path, facts)
			write(filepath.Join(run, "checkpoint.json"), object{"state": state})
			result := captureStdout(t, func() {
				if handled, code := localRead([]string{"intent", "inspect", id, "--project", root, "--json"}); !handled || code != 0 {
					t.Fatal(handled, code)
				}
			})
			var response struct{ Data object }
			if err := json.Unmarshal([]byte(result), &response); err != nil {
				t.Fatal(err)
			}
			available := tc.status == "potentially_available"
			if response.Data["resume_status"] != tc.status || (response.Data["next_command"] != nil) != available || strings.Contains(result, "kogen intent resume ") != available || !strings.Contains(result, "first failure: make-ci") {
				t.Fatalf("unexpected advice: %s", result)
			}
			if got, err := os.ReadFile(path); err != nil || string(got) != original {
				t.Fatal("inspect altered stored facts")
			}
		})
	}
}
