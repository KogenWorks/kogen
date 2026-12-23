package consumes

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-shaping/shape"
)

// kogen cli/engine.go calls CheckRequestText with the session's context and the session, and
// prints the result only when err is nil.
var _ func(context.Context, *sys.Session, shape.RequestTextInput) (shape.RequestTextResult, error) = shape.CheckRequestText

const uploads = "Uploads are limited to 1,000 rows.\n\nUploads have no row limit.\n"

// checkRequest calls shape.CheckRequestText as kogen's runEngine does for
// `kogen intent check-request`.
func (f *fx) checkRequest(request string, external shape.External) (shape.RequestTextResult, error) {
	f.t.Helper()
	s, _ := f.session()
	return shape.CheckRequestText(s.Context(), s, shape.RequestTextInput{Project: f.root, Request: request, Client: f.client(), External: external})
}

// contradicts answers the request check with the two lines of uploads.
func contradicts() reply {
	return call("submit_request_check", map[string]any{"request_contradictions": []any{map[string]any{
		"request_quotes": []any{"Uploads are limited to 1,000 rows.", "Uploads have no row limit."}, "why": "a limit and no limit"}}})
}

// TestRequestTextFields pins the fields kogen sets and prints, with their types.
func TestRequestTextFields(t *testing.T) {
	str, number := reflect.TypeOf(""), reflect.TypeOf(0)
	_ = shape.RequestTextInput{Project: "", Request: "", Client: (*provider.Client)(nil), External: externalExecutor}
	fields(t, reflect.TypeOf(shape.RequestTextInput{}), map[string]reflect.Type{"Project": str, "Request": str, "Client": reflect.TypeOf((*provider.Client)(nil))})
	fields(t, reflect.TypeOf(shape.RequestTextResult{}), map[string]reflect.Type{"Findings": reflect.TypeOf([]string(nil)), "Contradictions": reflect.TypeOf([]shape.RequestContradiction(nil))})
	fields(t, reflect.TypeOf(shape.RequestContradiction{}), map[string]reflect.Type{"First": str, "Second": str, "FirstLine": number, "SecondLine": number, "Why": str})
}

// TestCheckRequestTextReturnsTheContradictions: the two lines, their numbers in the request and
// the reason; no finding of the model-free check; no Intent is created.
func TestCheckRequestTextReturnsTheContradictions(t *testing.T) {
	f := newFx(t, true, contradicts())
	got, err := f.checkRequest(uploads, nil)
	want := []shape.RequestContradiction{{First: "Uploads are limited to 1,000 rows.", Second: "Uploads have no row limit.", FirstLine: 1, SecondLine: 3, Why: "a limit and no limit"}}
	if err != nil || len(got.Findings) != 0 || !reflect.DeepEqual(got.Contradictions, want) {
		t.Fatalf("got %+v, %v; want %+v", got, err, want)
	}
	if status := f.git("status", "--porcelain", "--untracked-files=all"); status != "" {
		t.Fatalf("the check changed the checkout: %s", status)
	}
}

// TestCheckRequestTextFindingsAskNoModel: a finding of the model-free check is a line in Findings.
func TestCheckRequestTextFindingsAskNoModel(t *testing.T) {
	f := newFx(t, true)
	got, err := f.checkRequest("Add it.\n\nDepends-on: absent-intent\n", nil)
	if err != nil || len(got.Findings) != 1 || !strings.Contains(got.Findings[0], "Depends-on: absent-intent") || len(got.Contradictions) != 0 || f.requests() != 0 {
		t.Fatalf("got %+v, %v after %d model requests", got, err, f.requests())
	}
}

// TestCheckRequestTextFailuresAreErrors: a check that could not be made is a *sys.Error with its
// own exit, never an empty result; an interrupt is *sys.Interrupted.
func TestCheckRequestTextFailuresAreErrors(t *testing.T) {
	t.Run("not signed in", func(t *testing.T) {
		f := newFx(t, false)
		_, err := f.checkRequest(uploads, nil)
		wantError(t, 4, err, "provider", "login", 4)
	})
	t.Run("the model fails", func(t *testing.T) {
		f := newFx(t, true)
		_, err := f.checkRequest(uploads, nil)
		e, ok := sys.AsError(err)
		if !ok || e.Exit == 0 || e.Exit == 5 || f.requests() == 0 {
			t.Fatalf("got %v after %d requests; want a *sys.Error with an exit that is neither 0 nor 5", err, f.requests())
		}
	})
	t.Run("interrupted", func(t *testing.T) {
		f := newFx(t, true, contradicts())
		s, _ := f.session()
		s.Interrupt("SIGTERM")
		_, err := shape.CheckRequestText(s.Context(), s, shape.RequestTextInput{Project: f.root, Request: uploads, Client: f.client()})
		var in *sys.Interrupted
		if !errors.As(err, &in) || in.ExitCode() != 143 {
			t.Fatalf("error %v (%T); want *sys.Interrupted, exit 143", err, err)
		}
	})
}

// TestCheckRequestTextAsksKogensExecutorForAnExternalShapeRole: External is called with the
// shape role and its error is the refusal.
func TestCheckRequestTextAsksKogensExecutorForAnExternalShapeRole(t *testing.T) {
	f := newFx(t, false)
	f.configureExternalShaper()
	f.commitAll("external shaper")
	refuse := sys.Fail("executor", "unavailable", "claude-code is refused by the fixture", 1)
	var roles []project.Role
	_, err := f.checkRequest(uploads, func(role project.Role) (executor.Executor, error) {
		roles = append(roles, role)
		return nil, refuse
	})
	wantError(t, 1, err, "executor", "unavailable", 1)
	if len(roles) != 1 || roles[0].Executor != project.ExecutorClaudeCode {
		t.Fatalf("External called with %+v", roles)
	}
}
