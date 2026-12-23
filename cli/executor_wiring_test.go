package main

import (
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestExternalExecutorWiring(t *testing.T) {
	ex, err := externalExecutor(project.Role{Executor: project.ExecutorClaudeCode, Model: "m", Effort: "e"})
	if err != nil || ex == nil {
		t.Fatalf("claude-code: %v %v", ex, err)
	}
	if ex, err := externalExecutor(project.Role{Executor: "codex"}); ex != nil || err == nil {
		t.Fatalf("an unknown executor is refused: %v %v", ex, err)
	} else if se, ok := sys.AsError(err); !ok || se.Class != "executor" || se.Reason != executor.ReasonUnavailable {
		t.Fatalf("error %v", err)
	}
}

// Shape uses externalExecutor, Build and Review use the receipts route: both are the adapter of
// kogen-executor, whose models can receive images in every role.
func TestClaudeCodeRoutesUseTheSharedAdapter(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var receipts claudeCodeReceipts
	for _, tc := range []struct {
		name  string
		route func(project.Role) (executor.Executor, error)
	}{
		{"externalExecutor", externalExecutor},
		{"receipts.external", receipts.external},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ex, err := tc.route(project.Role{Executor: project.ExecutorClaudeCode})
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "externalExecutor" {
				typ := reflect.TypeOf(ex)
				if typ.Kind() == reflect.Pointer {
					typ = typ.Elem()
				}
				if got, want := typ.PkgPath(), "github.com/KogenAI/kogen-executor/executor/claudecode"; got != want {
					t.Errorf("adapter package: got %q, want %q", got, want)
				}
			}
			d := ex.Describe()
			if !d.Capabilities.Images {
				t.Error("Capabilities.Images: got false, want true")
			}
			for _, role := range []string{executor.RoleShape, executor.RoleBuild, executor.RoleReview} {
				if c, ok := d.For(role); !ok || !c.Images {
					t.Errorf("%s images: got %v (served %v), want true", role, c.Images, ok)
				}
			}
		})
	}
}
