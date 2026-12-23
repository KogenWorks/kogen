package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
)

func TestPublishClaudeCodeReceiptPreservesPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	if err := os.WriteFile(path, []byte("{\"status\":\"landed\"}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}
	data := []byte("{\"status\":\"landed\",\"claude_code_version\":\"2.1.318\",\"claude_code_source\":\"pinned\"}\n")
	if err := publishClaudeCodeReceipt(path, data); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(data) {
		t.Fatalf("result = %q, want %q", got, data)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o640 {
		t.Fatalf("permissions = %o, want 640", st.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "result.json" {
		t.Fatalf("unexpected files after publication: %v", entries)
	}
}

// A file size limit fails the write after the temporary file exists. The limit holds for a whole
// process, so the publication runs in a test process of its own.
func TestPublishClaudeCodeReceiptFailedWriteKeepsTheOldResult(t *testing.T) {
	const childDir = "KOGEN_TEST_FAILED_RECEIPT_DIR"
	const old = "{\"status\":\"landed\"}\n"
	if dir, child := os.LookupEnv(childDir); child {
		// The kernel signals the write that passes the limit; ignored, the write returns EFBIG.
		signal.Ignore(syscall.SIGXFSZ)
		var limit syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &limit); err != nil {
			t.Fatal(err)
		}
		if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 8, Max: limit.Max}); err != nil {
			t.Fatal(err)
		}
		err := publishClaudeCodeReceipt(filepath.Join(dir, "result.json"), []byte("{\"status\":\"landed\",\"claude_code_version\":\"2.1.318\"}\n"))
		if !errors.Is(err, syscall.EFBIG) {
			t.Fatalf("publish: got error %v, want %v", err, syscall.EFBIG)
		}
		return
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	child := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$", "-test.count=1")
	child.Env = append(os.Environ(), childDir+"="+dir)
	if out, err := child.CombinedOutput(); err != nil {
		t.Fatalf("publication under a file size limit: %v\n%s", err, out)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != old {
		t.Errorf("result: got %q, want %q", got, old)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "result.json" {
		t.Errorf("files: got %v, want only result.json", entries)
	}
}

// The engine's receipt decorator consumes the adapter's public start event.
// Real runtime selection and interleaved processes are covered by acceptance.
type receiptStartExecutor struct {
	executor.Executor
	event map[string]any
}

func (e receiptStartExecutor) Start(_ context.Context, _ executor.Task, emit executor.Sink) (executor.Session, error) {
	emit(e.event)
	return nil, nil
}

func TestClaudeCodeReceiptsOwnStartIdentity(t *testing.T) {
	root := t.TempDir()
	writeResult := func(id, data string) string {
		t.Helper()
		path := filepath.Join(root, ".kogen", "local", "runs", id, "result.json")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	start := func(r *claudeCodeReceipts, id, role, version, source string) {
		t.Helper()
		event := map[string]any{"event": "executor_started", "claude_code_version": version, "claude_code_source": source}
		e := receiptExecutor{Executor: receiptStartExecutor{event: event}, receipts: r}
		forwarded := false
		_, err := e.Start(context.Background(), executor.Task{RunID: id, Role: role}, func(got map[string]any) {
			forwarded = got["claude_code_version"] == version
		})
		if err != nil || !forwarded {
			t.Fatalf("start: %v, forwarded=%v", err, forwarded)
		}
		// Publication must retain copied values, not the mutable event object.
		event["claude_code_version"] = "later selection"
		event["claude_code_source"] = "later selection"
	}
	var a, b claudeCodeReceipts
	start(&a, "A", executor.RoleBuild, "2.1.318", "pinned")
	start(&b, "B", executor.RoleBuild, "2.1.319", "updated")
	foreign := writeResult("B", `{"status":"stopped"}`)
	if err := b.stamp(root); err != nil {
		t.Fatal(err)
	}
	// The foreign builder changes its completed result while A is still alive.
	foreignData := `{"status":"changed","claude_code_version":"2.1.319","claude_code_source":"updated"}`
	writeResult("B", foreignData)
	own := writeResult("A", `{"status":"stopped"}`)
	// A review start must not overwrite A's builder identity.
	start(&a, "A", executor.RoleReview, "2.1.320", "updated")
	if err := a.stamp(root); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(foreign)
	if err != nil || string(got) != foreignData {
		t.Fatalf("foreign result changed: %s (%v)", got, err)
	}
	got, err = os.ReadFile(own)
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(got, &result); err != nil {
		t.Fatal(err)
	}
	if result["claude_code_version"] != "2.1.318" || result["claude_code_source"] != "pinned" || result["status"] != "stopped" {
		t.Fatalf("own result = %s", got)
	}
}

func TestClaudeCodeReceiptsSourceOfAStartEvent(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event map[string]any
		want  string
	}{
		{"names none", map[string]any{"event": "executor_started", "claude_code_version": "2.1.318 (Claude Code)"}, "pinned"},
		{"names updated", map[string]any{"event": "executor_started", "claude_code_version": "2.1.319 (Claude Code)", "claude_code_source": "updated"}, "updated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var r claudeCodeReceipts
			e := receiptExecutor{Executor: receiptStartExecutor{event: tc.event}, receipts: &r}
			if _, err := e.Start(t.Context(), executor.Task{RunID: "A", Role: executor.RoleBuild}, nil); err != nil {
				t.Fatal(err)
			}
			if got := r.byRun["A"].source; got != tc.want {
				t.Errorf("source: got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClaudeCodeReceiptsStampIgnoresNonLocalRunIDs(t *testing.T) {
	for _, tc := range []struct{ name, id string }{
		{"empty", ""},
		{"dot", "."},
		{"dotdot", ".."},
		{"parent", "../outside"},
		{"absolute", "/abs"},
		{"nested", "nested/run"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			runs := filepath.Join(root, ".kogen", "local", "runs")
			original := "{\"status\":\"stopped\"}\n"
			write := func(dir string) string {
				t.Helper()
				if err := os.MkdirAll(dir, 0o700); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join(dir, "result.json")
				if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			}
			paths := []string{write(runs), write(filepath.Dir(runs)), write(filepath.Join(filepath.Dir(runs), "outside")), write(filepath.Join(runs, "abs")), write(filepath.Join(runs, "nested", "run"))}
			own := write(filepath.Join(runs, "run-1"))
			r := claudeCodeReceipts{byRun: map[string]claudeCodeReceipt{
				tc.id:   {version: "2.1.318", source: "pinned"},
				"run-1": {version: "2.1.318", source: "pinned"},
			}}
			if err := r.stamp(root); err != nil {
				t.Fatalf("stamp got error %v, want nil", err)
			}
			for _, path := range paths {
				got, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != original {
					t.Errorf("result %s: got %q, want %q", path, got, original)
				}
			}
			data, err := os.ReadFile(own)
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]string
			if err := json.Unmarshal(data, &result); err != nil {
				t.Fatal(err)
			}
			if len(result) != 3 || result["status"] != "stopped" || result["claude_code_version"] != "2.1.318" || result["claude_code_source"] != "pinned" {
				t.Errorf("valid result: got %s, want status and both receipt fields", data)
			}
		})
	}
}
