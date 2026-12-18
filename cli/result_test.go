package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// readStageResult reads .kogen/local/results/<slug>/<stage>.json of the fixture project.
func readStageResult(t *testing.T, c *approveCLI, stage string) map[string]any {
	t.Helper()
	dir := filepath.Join(c.Root, ".kogen", "local", "results", approveSlug)
	raw, err := os.ReadFile(filepath.Join(dir, stage+".json"))
	if err != nil {
		t.Fatalf("no %s result: %v", stage, err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("%s result is not JSON: %v\n%s", stage, err, raw)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".*.tmp")); len(left) > 0 {
		t.Errorf("temporary result files left behind: %v", left)
	}
	return m
}

// A stage writes one machine-readable result, so the lane never parses the text: a card
// that awaits its hash, a refusal with its code and line, and a successful approval.
func TestIntentStageResultFiles(t *testing.T) {
	t.Parallel()
	c := buildApproveCLI(t, approveSpec{
		Setup:  []string{"sh ./setup.sh"},
		Accept: "sh ./accept.sh",
		Scripts: map[string]string{
			"setup.sh":  "#!/bin/sh\nexit 0\n",
			"accept.sh": "#!/bin/sh\ncp '@AUX@/green.ndjson' \"$KOGEN_ACCEPTANCE_REPORT\"\n",
		},
	})
	card := c.card(2 * time.Minute)
	hash := fullHashRe.FindString(card.Stdout)
	if card.Exit != 5 || hash == "" {
		t.Fatalf("card exit %d, hash %q\n%s\n%s", card.Exit, hash, card.Stdout, card.Stderr)
	}
	r := readStageResult(t, c, "approve")
	if r["schema"] != float64(1) || r["stage"] != "approve" || r["slug"] != approveSlug || r["outcome"] != "pending" ||
		r["exit"] != float64(5) || r["card_sha256"] != hash {
		t.Errorf("card result = %v", r)
	}

	bad := c.run(time.Minute, "intent", "approve", approveSlug, strings.Repeat("0", 64))
	if bad.Exit == 0 {
		t.Fatalf("a wrong hash was approved:\n%s", bad.Stdout)
	}
	line := strings.SplitN(bad.Stdout, "\n", 2)[0]
	r = readStageResult(t, c, "approve")
	if r["outcome"] != "refused" || r["line"] != line || r["exit"] != float64(bad.Exit) ||
		r["code"] != strings.SplitN(line, ":", 2)[0] || !strings.Contains(line, "/") {
		t.Errorf("refusal result = %v, want the refusal line %q", r, line)
	}

	ok := c.run(time.Minute, "intent", "approve", approveSlug, hash)
	if ok.Exit != 0 {
		t.Fatalf("approval exit %d\n%s\n%s", ok.Exit, ok.Stdout, ok.Stderr)
	}
	r = readStageResult(t, c, "approve")
	if r["outcome"] != "ok" || r["code"] != nil || r["exit"] != float64(0) || r["card_sha256"] != hash || r["next"] != "Next: kogen intent build "+approveSlug {
		t.Errorf("approval result = %v", r)
	}

	// A refusal before any model or command runs is covered too (the request file is absent).
	shape := c.run(time.Minute, "intent", "shape", approveSlug, filepath.Join(c.Aux, "absent.md"))
	r = readStageResult(t, c, "shape")
	if shape.Exit != 2 || r["outcome"] != "refused" || r["code"] != "intent/request_unavailable" {
		t.Errorf("shape refusal result = %v (exit %d)", r, shape.Exit)
	}
}

func TestIntentBuildResultAttempt(t *testing.T) {
	const id = "1a2b3c4d"
	const commit = "7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a"
	for _, tc := range []struct {
		name, line, outcome string
		exit                int
		commit              bool
	}{
		{"landed", "landed " + approveSlug + " 7a7a7a7a (Build " + id + ")", "ok", 0, true},
		{"already present", "already present " + approveSlug + " at HEAD " + commit + " (Build " + id + ")", "ok", 0, true},
		{"failed", "failed " + approveSlug + ": no_progress (Build " + id + ")", "failed", 1, false},
		{"stopped", "stopped " + approveSlug + ": interrupted (Build " + id + ")", "stopped", 130, false},
		{"no attempt", "", "failed", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			writeRun := func(run, value string) {
				t.Helper()
				dir := filepath.Join(project, ".kogen", "local", "runs", run)
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte(`{"commit":"`+value+`"}`), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			code := withResult(&invocation{command: "build", slug: approveSlug}, project, func() int {
				if tc.line != "" {
					value := ""
					if tc.commit {
						value = commit
					}
					writeRun(id, value)
				}
				writeRun("9c0d1e2f", strings.Repeat("3d", 20))
				// Split writes and an unterminated final line use the same output path as Build.
				out := seenWriter{io.Discard}
				mid := len(tc.line) / 2
				out.Write([]byte(tc.line[:mid]))
				out.Write([]byte(tc.line[mid:]))
				return tc.exit
			})
			r := readStageResult(t, &approveCLI{Root: project}, "build")
			if code != tc.exit || r["exit"] != float64(tc.exit) || r["outcome"] != tc.outcome {
				t.Fatalf("exit %d, result %v", code, r)
			}
			if tc.line == "" {
				if _, ok := r["build_id"]; ok {
					t.Errorf("no attempt reported, result %v", r)
				}
			} else if r["build_id"] != id {
				t.Errorf("wrong attempt: %v", r)
			}
			if tc.commit {
				if r["commit"] != commit {
					t.Errorf("wrong commit: %v", r)
				}
			} else if _, ok := r["commit"]; ok {
				t.Errorf("unexpected commit: %v", r)
			}
			if tc.outcome == "failed" || tc.outcome == "stopped" {
				if tc.line != "" && r["line"] != tc.line {
					t.Errorf("diagnostic changed: %v", r)
				}
			}
		})
	}
}

func TestIntentBuildResultCRLF(t *testing.T) {
	const card = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	const commit = "7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a"
	for _, tc := range []struct {
		name, terminal, outcome, line, buildID, commit string
		exit                                           int
	}{
		{"landed", "landed " + approveSlug + " 7a7a7a7a (Build 1a2b3c4d)", "ok", "", "1a2b3c4d", commit, 0},
		{"failed", "failed " + approveSlug + ": no_progress (Build 1a2b3c4d)", "failed", "failed " + approveSlug + ": no_progress (Build 1a2b3c4d)", "1a2b3c4d", "", 1},
		{"stopped", "stopped " + approveSlug + ": interrupted (Build 1a2b3c4d)", "stopped", "stopped " + approveSlug + ": interrupted (Build 1a2b3c4d)", "1a2b3c4d", "", 130},
		{"last", "checks: tests passed", "failed", "checks: tests passed", "", "", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			if tc.commit != "" {
				dir := filepath.Join(project, ".kogen", "local", "runs", "1a2b3c4d")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte(`{"commit":"`+tc.commit+`"}`), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			output := "Next: kogen intent build " + approveSlug + "\r\nSHA-256: " + card + "\r\n" + tc.terminal + "\r\n"
			if tc.name == "failed" || tc.name == "stopped" {
				output += "checks: tests passed\r\n"
			}
			var stdout strings.Builder
			withResult(&invocation{command: "build", slug: approveSlug}, project, func() int {
				out := seenWriter{&stdout}
				out.Write([]byte(output))
				return tc.exit
			})
			if stdout.String() != output {
				t.Errorf("stdout got %q, want %q", stdout.String(), output)
			}
			r := readStageResult(t, &approveCLI{Root: project}, "build")
			for field, want := range map[string]string{"outcome": tc.outcome, "line": tc.line, "build_id": tc.buildID, "commit": tc.commit, "card_sha256": card, "next": "Next: kogen intent build " + approveSlug} {
				got, _ := r[field].(string)
				if got != want {
					t.Errorf("%s got %q, want %q", field, got, want)
				}
			}
		})
	}
}

func TestWithResultSkipsShortInvalidSlugs(t *testing.T) {
	cases := []struct {
		name  string
		slug  string
		stage string
	}{
		{name: "one-char shape", slug: "a", stage: "shape"},
		{name: "one-char approve", slug: "a", stage: "approve"},
		{name: "one-char build", slug: "a", stage: "build"},
		{name: "two-char shape", slug: "ab", stage: "shape"},
		{name: "two-char approve", slug: "ab", stage: "approve"},
		{name: "two-char build", slug: "ab", stage: "build"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			got := withResult(&invocation{command: tc.stage, slug: tc.slug}, project, func() int {
				return 2
			})
			if got != 2 {
				t.Fatalf("exit got %d, want 2", got)
			}
			dir := filepath.Join(project, ".kogen", "local", "results", tc.slug)
			if _, err := os.Stat(dir); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("result dir %s stat err got %v, want %v", dir, err, os.ErrNotExist)
			}
			file := filepath.Join(dir, tc.stage+".json")
			if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("result file %s stat err got %v, want %v", file, err, os.ErrNotExist)
			}
		})
	}
}
