package claudecode

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/KogenAI/kogen-loop/sys"
)

// TestAcceptanceEventsBeforeInit feeds the lines of KOGEN_ACCEPTANCE_ROUND to one round and writes
// what the round did to the file it names. It asserts nothing: the steps compare the observation.
func TestAcceptanceEventsBeforeInit(t *testing.T) {
	var in struct {
		Root, Session, Role, Output string
		Lines                       []string
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_ACCEPTANCE_ROUND")), &in); err != nil {
		t.Fatal(err)
	}
	type failure struct{ Reason, Detail string }
	failed := func(err error) *failure {
		if err == nil {
			return nil
		}
		e, ok := sys.AsError(err)
		if !ok {
			t.Fatalf("got untyped error %v, want a typed one", err)
		}
		return &failure{e.Reason, e.Detail}
	}
	out := struct {
		Accepted        int
		Refused, Finish *failure
		Events          []map[string]any
		Profile         map[string]any
	}{Events: []map[string]any{}, Profile: map[string]any{}}
	r := roundRun{s: &session{a: &adapter{}, role: in.Role, sessionID: in.Session, root: in.Root, emit: func(event map[string]any) {
		out.Events = append(out.Events, event)
	}}}
	for _, line := range in.Lines {
		if out.Refused = failed(r.line([]byte(line))); out.Refused != nil {
			break
		}
		out.Accepted++
	}
	if out.Refused == nil {
		_, err := r.finish(0, false, "")
		out.Finish = failed(err)
	}
	r.addProfile(out.Profile)
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(in.Output, b, 0o600); err != nil {
		t.Fatal(err)
	}
}
