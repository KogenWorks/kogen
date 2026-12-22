package claudecode

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-executor/executor"
	"github.com/KogenAI/kogen-loop/sys"
)

func TestEventsBeforeInit(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initEvent := `{"type":"system","subtype":"init","apiKeySource":"none","session_id":"fixture","permissionMode":"acceptEdits","mcp_servers":[],"cwd":` + jsonString(t, root) + `}`
	resultEvent := `{"type":"result","session_id":"fixture","subtype":"success","is_error":false,"result":"done","structured_output":{}}`

	cases := []struct {
		name           string
		lines          []string
		wantRefused    bool
		wantReason     string
		wantDetail     string
		wantFinishErr  bool
		wantIgnored    map[string]int
		wantNoCompact  bool
		wantRoundEnded bool
	}{
		{
			name: "unknown system event before init is counted and skipped",
			lines: []string{
				`{"type":"system","subtype":"dev_intent"}`,
				initEvent,
				resultEvent,
			},
			wantIgnored:    map[string]int{"system/dev_intent": 1},
			wantRoundEnded: true,
		},
		{
			name: "compact_boundary before init is only counted",
			lines: []string{
				`{"type":"system","subtype":"compact_boundary","compact_metadata":{"trigger":"auto","pre_tokens":1000}}`,
				initEvent,
				resultEvent,
			},
			wantIgnored:    map[string]int{"system/compact_boundary": 1},
			wantNoCompact:  true,
			wantRoundEnded: true,
		},
		{
			name: "assistant event before init after ignored event fails",
			lines: []string{
				`{"type":"system","subtype":"dev_intent"}`,
				`{"type":"assistant"}`,
			},
			wantRefused: true,
			wantReason:  executor.ReasonProtocol,
			wantDetail:  `the first event was "assistant/", not system/init`,
			wantIgnored: map[string]int{"system/dev_intent": 1},
		},
		{
			name: "documented startup events are not counted and init is still required",
			lines: []string{
				`{"type":"system","subtype":"hook_started"}`,
				`{"type":"system","subtype":"hook_response"}`,
				`{"type":"system","subtype":"plugin_install"}`,
				`{"type":"system","subtype":"dev_intent"}`,
			},
			wantFinishErr: true,
			wantReason:    executor.ReasonProtocol,
			wantIgnored:   map[string]int{"system/dev_intent": 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var events []map[string]any
			r := roundRun{s: &session{
				a:         &adapter{},
				role:      executor.RoleBuild,
				sessionID: "fixture",
				root:      root,
				emit: func(event map[string]any) {
					events = append(events, event)
				},
			}}

			var lineErr error
			for i, line := range tc.lines {
				if err := r.line([]byte(line)); err != nil {
					if i != len(tc.lines)-1 {
						t.Fatalf("line %d refused unexpectedly: got %v, want accepted", i, err)
					}
					lineErr = err
					break
				}
			}

			if tc.wantRefused {
				e, ok := sys.AsError(lineErr)
				if !ok || e.Reason != tc.wantReason || e.Detail != tc.wantDetail {
					t.Fatalf("got refusal %v, want reason %q and detail %q", lineErr, tc.wantReason, tc.wantDetail)
				}
			} else if lineErr != nil {
				t.Fatalf("got unexpected line error %v, want nil", lineErr)
			} else {
				_, finishErr := r.finish(0, false, "")
				if tc.wantFinishErr {
					e, ok := sys.AsError(finishErr)
					if !ok || e.Reason != tc.wantReason {
						t.Fatalf("got finish error %v, want reason %q", finishErr, tc.wantReason)
					}
				} else if finishErr != nil {
					t.Fatalf("got finish error %v, want nil", finishErr)
				}
			}

			if !reflect.DeepEqual(r.ignored, tc.wantIgnored) {
				t.Fatalf("got ignored events %v, want %v", r.ignored, tc.wantIgnored)
			}

			if tc.wantNoCompact {
				for _, ev := range events {
					if ev["event"] == "executor_context_compacted" {
						t.Fatalf("got unexpected executor_context_compacted event %v, want none", ev)
					}
				}
			}

			if tc.wantRoundEnded {
				var ended map[string]any
				for _, ev := range events {
					if ev["event"] == "executor_round_ended" {
						ended = ev
					}
				}
				if ended == nil {
					t.Fatalf("got no executor_round_ended event, want one with ignored_events %v", tc.wantIgnored)
				}
				if !reflect.DeepEqual(ended["ignored_events"], tc.wantIgnored) {
					t.Fatalf("got executor_round_ended ignored_events %v, want %v", ended["ignored_events"], tc.wantIgnored)
				}
			}
		})
	}
}

func jsonString(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
