package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/sys"
)

// Exercise the adapter selected by the CLI with the acceptance harness in a private home.
func claudeFixtureSession(t *testing.T, role, property, script string) (executor.Session, string) {
	t.Helper()
	home, state := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(claudecode.SeamEnv, "http://127.0.0.1:9")
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(repoRoot(t), "test/acceptance/fixtures/claude/fake-claude.js")
	if err := os.MkdirAll(claudecode.RuntimeDir(home), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(p, s string, mode os.FileMode) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), mode); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(state, "script.json")
	write(path, script, 0600)
	write(claudecode.RuntimePath(home), fmt.Sprintf("#!/bin/sh\nKOGEN_FAKE_CLAUDE_SCRIPT='%s' KOGEN_FAKE_CLAUDE_STATE='%s' exec '%s' '%s' \"$@\"\n", path, state, node, fake), 0700)
	write(filepath.Join(claudecode.Root(home), "harness.json"), `{"checked_at":"`+time.Now().UTC().Format(time.RFC3339)+`"}`, 0600)
	var receipts claudeCodeReceipts
	route := externalExecutor
	if role != executor.RoleShape {
		route = receipts.external
	}
	e, err := route(project.Role{Executor: project.ExecutorClaudeCode})
	if err != nil {
		t.Fatal(err)
	}
	d := e.Describe()
	if c, ok := d.For(role); !ok || c.MaxRounds != 0 || d.Capabilities.MaxRounds != 0 {
		t.Errorf("unexpected round limit, role %d global %d", c.MaxRounds, d.Capabilities.MaxRounds)
	}
	s, err := e.Start(t.Context(), executor.Task{
		Role: role, Root: t.TempDir(), Home: home, Dir: t.TempDir(),
		Model: "claude-sonnet-5-5", Effort: "low", RunID: "probe",
		Brief:     executor.Brief{Stable: "fixture", Dynamic: "verify"},
		Schema:    json.RawMessage(`{"type":"object","properties":{"` + property + `":{}}}`),
		Protected: []string{"protected.txt"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	if role == executor.RoleBuild {
		if r := receipts.byRun["probe"]; r.version != claudecode.Version || r.source != "pinned" {
			t.Errorf("builder receipt %+v", r)
		}
	}
	return s, state
}

func TestClaudeAdvisoryTargets(t *testing.T) {
	const script = `{"roles":{"shape":{"rounds":[{"structured":{"files":[]}}]},"build":{"rounds":[{}]},"review":{"rounds":[{"structured":{"verdict":"approve","findings":[]}}]}}}`
	for _, tc := range []struct{ role, property, framing string }{
		{executor.RoleShape, "files", claudecode.ShapeConstraints},
		{executor.RoleBuild, "blocker", claudecode.Constraints},
		{executor.RoleReview, "verdict", claudecode.ReviewConstraints},
	} {
		t.Run(tc.role, func(t *testing.T) {
			s, state := claudeFixtureSession(t, tc.role, tc.property, script)
			read := func(path string) string {
				t.Helper()
				b, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				return string(b)
			}
			var in executor.Input
			for n := 1; n <= 7; n++ {
				idFlag := "--session-id"
				if n > 1 {
					in.Feedback = fmt.Sprintf("failure %d", n)
					idFlag = "--resume"
				}
				r, err := s.Round(t.Context(), in)
				if err != nil {
					t.Fatalf("round %d: %v", n, err)
				}
				if r.Ending != executor.EndFinish || r.Usage.Output == nil || *r.Usage.Output != 50 ||
					r.Usage.CostUSD == nil || *r.Usage.CostUSD <= 0 {
					t.Fatalf("round %d: %+v", n, r)
				}
				var args []string
				if err := json.Unmarshal([]byte(read(filepath.Join(state, fmt.Sprintf("argv-%d.json", n)))), &args); err != nil {
					t.Fatal(err)
				}
				value := func(flag string) string {
					t.Helper()
					i := slices.Index(args, flag)
					if i < 0 || i+1 >= len(args) {
						t.Fatalf("round %d missing %s", n, flag)
					}
					return args[i+1]
				}
				if slices.Contains(args, "--max-turns") {
					t.Errorf("round %d enforces turn limit", n)
				}
				if value(idFlag) != s.Handle().SessionID || !strings.Contains(value("--json-schema"), tc.property) ||
					!strings.Contains(read(value("--settings")), "PreToolUse") {
					t.Fatalf("round %d lost session, schema or hooks", n)
				}
				if n == 1 && (value("--append-system-prompt") != tc.framing || !strings.Contains(read(filepath.Join(state, "prompt-1.txt")), tc.framing)) {
					t.Error("role guidance differs from Executor")
				}
			}
			_, err := s.Round(t.Context(), in)
			if e, ok := sys.AsError(err); !ok || e.Reason != executor.ReasonRepeatedFailure {
				t.Fatalf("unchanged feedback: %v", err)
			}
			if _, err := s.Round(t.Context(), executor.Input{Feedback: "different"}); err == nil || read(filepath.Join(state, "calls")) != "7" {
				t.Error("ran again after repeated failure")
			}
		})
	}
}

func TestClaudeReportedTurnLimit(t *testing.T) {
	s, _ := claudeFixtureSession(t, executor.RoleBuild, "blocker", `{"rounds":[{"end":"max_turns"}]}`)
	r, err := s.Round(t.Context(), executor.Input{})
	if err != nil || r.Ending != executor.EndNoCall || !strings.Contains(r.Claim, "turn limit") || strings.Contains(r.Claim, "150") || r.Usage.Output == nil {
		t.Fatalf("provider stop: %+v, %v", r, err)
	}
}
