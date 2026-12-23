package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-executor/executor/claudecode"
)

// stageRequest is what a step asks for; it arrives as JSON in KOGEN_STAGE_REQUEST.
type stageRequest struct {
	Observe  string  // executors, round, start or stamp
	Role     string  // round and start
	HoursOld float64 // round and start: the age of the last update check
	Script   string  // round and start: the script file of the scripted agent program
	Fake     string  // round and start: the scripted agent program
	Node     string
	Event    map[string]any // stamp: the executor_started event
	Output   string         // where the observation goes, as JSON
}

// TestObserveStageAdapter reports what the program's own routes do. It asserts nothing about
// them: the expected values are in the feature.
func TestObserveStageAdapter(t *testing.T) {
	var req stageRequest
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_STAGE_REQUEST")), &req); err != nil {
		t.Fatalf("KOGEN_STAGE_REQUEST: %v", err)
	}
	var seen any
	switch req.Observe {
	case "executors":
		seen = observeStageExecutors(t)
	case "round", "start":
		seen = observeStageSession(t, req)
	case "stamp":
		seen = observeStageStamp(t, req.Event)
	default:
		t.Fatalf("unknown observation %q", req.Observe)
	}
	out, err := json.Marshal(seen)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(req.Output, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

func stageRoute(t *testing.T, name string) executor.Executor {
	t.Helper()
	var receipts claudeCodeReceipts
	route := externalExecutor
	if name == "receipts.external" {
		route = receipts.external
	}
	e, err := route(project.Role{Executor: project.ExecutorClaudeCode})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func observeStageExecutors(t *testing.T) any {
	t.Setenv("HOME", t.TempDir())
	typ := reflect.TypeOf(stageRoute(t, "externalExecutor"))
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	images := map[string]map[string]bool{}
	for _, name := range []string{"externalExecutor", "receipts.external"} {
		d := stageRoute(t, name).Describe()
		images[name] = map[string]bool{"Capabilities": d.Capabilities.Images}
		for _, role := range []string{executor.RoleShape, executor.RoleBuild, executor.RoleReview} {
			c, ok := d.For(role)
			images[name][role] = ok && c.Images
		}
	}
	return map[string]any{"package": typ.PkgPath(), "images": images}
}

// observeStageSession starts the role as Shape (externalExecutor) or Build and Review
// (receipts.external) do, in a private home whose agent program is the scripted one and whose
// download origin is a loopback server. "round" also runs one round.
func observeStageSession(t *testing.T, req stageRequest) any {
	home, state := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	var mu sync.Mutex
	requests := []string{}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests = append(requests, r.Method+" "+r.URL.Path)
		mu.Unlock()
		if r.URL.Path != "/latest" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintln(w, claudecode.Version)
	}))
	defer origin.Close()
	t.Setenv(claudecode.SeamEnv, origin.URL)

	write := func(path, text string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(claudecode.RuntimePath(home), fmt.Sprintf("#!/bin/sh\nKOGEN_FAKE_CLAUDE_SCRIPT='%s' KOGEN_FAKE_CLAUDE_STATE='%s' exec '%s' '%s' \"$@\"\n",
		req.Script, state, req.Node, req.Fake), 0o700)
	checked := time.Now().Add(-time.Duration(req.HoursOld * float64(time.Hour))).UTC().Format(time.RFC3339)
	write(filepath.Join(claudecode.Root(home), "harness.json"), `{"checked_at":"`+checked+`"}`, 0o600)

	route, property := "receipts.external", map[string]string{
		executor.RoleShape: "files", executor.RoleBuild: "blocker", executor.RoleReview: "verdict"}[req.Role]
	if req.Role == executor.RoleShape {
		route = "externalExecutor"
	}
	root := t.TempDir()
	write(filepath.Join(root, "fixture.txt"), "fixture\n", 0o600)
	events := []map[string]any{}
	session, err := stageRoute(t, route).Start(t.Context(), executor.Task{
		Role: req.Role, Root: root, Home: home, Dir: t.TempDir(),
		Model: "claude-sonnet-5-5", Effort: "low", RunID: "probe",
		Brief:  executor.Brief{Stable: "fixture", Dynamic: "verify"},
		Schema: json.RawMessage(`{"type":"object","properties":{"` + property + `":{}}}`),
	}, func(event map[string]any) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("start of the %s role: %v", req.Role, err)
	}
	defer session.Close()
	seen := map[string]any{}
	if req.Observe == "round" {
		result, err := session.Round(t.Context(), executor.Input{})
		seen["error"], seen["ending"] = "", result.Ending
		if err != nil {
			seen["error"] = err.Error()
		}
		if argv, err := os.ReadFile(filepath.Join(state, "argv-1.json")); err == nil {
			seen["arguments"] = json.RawMessage(argv)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	seen["requests"], seen["events"] = requests, events
	return seen
}

type stageStartEvent struct {
	executor.Executor
	event map[string]any
}

func (e stageStartEvent) Start(_ context.Context, _ executor.Task, emit executor.Sink) (executor.Session, error) {
	emit(e.event)
	return nil, nil
}

// observeStageStamp is the result.json of a Build whose adapter emitted event at its start.
func observeStageStamp(t *testing.T, event map[string]any) any {
	root := t.TempDir()
	path := filepath.Join(root, ".kogen", "local", "runs", "probe", "result.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{\"status\":\"landed\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var receipts claudeCodeReceipts
	e := receiptExecutor{Executor: stageStartEvent{event: event}, receipts: &receipts}
	if _, err := e.Start(t.Context(), executor.Task{Role: executor.RoleBuild, RunID: "probe"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := receipts.stamp(root); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return json.RawMessage(b)
}
