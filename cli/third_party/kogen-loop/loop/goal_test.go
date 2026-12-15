package loop

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

func TestGoalErrorsAndResumeReached(t *testing.T) {
	ctx := context.Background()
	sentinel := errors.New("goal failure")
	g := GoalLoop{Goal: func(context.Context) ([]string, error) { return nil, sentinel }}
	if _, err := g.Resume(ctx); err != sentinel {
		t.Fatalf("goal error = %v", err)
	}
	g.Goal = func(context.Context) ([]string, error) { return nil, nil }
	result, err := g.Resume(ctx)
	if err != nil || result.Outcome != GoalReached || result.Turns != 0 || result.Conversations != 0 {
		t.Fatalf("result = %+v, error = %v", result, err)
	}
	sentinel = errors.New("tree failure")
	g.Goal = func(context.Context) ([]string, error) { return []string{"open"}, nil }
	g.Tree = func(context.Context) (string, error) { return "", sentinel }
	if _, err := g.Resume(ctx); err != sentinel {
		t.Fatalf("tree error = %v", err)
	}
}

func TestGoalErrorsAfterTurn(t *testing.T) {
	ctx := context.Background()
	sentinel := errors.New("failure")
	for _, treeFailure := range []bool{false, true} {
		g := GoalLoop{
			Requester: &scriptRequester{script: [][]map[string]any{{{"type": "message", "role": "assistant"}}}},
			Goal: func(context.Context) ([]string, error) {
				if !treeFailure {
					return nil, sentinel
				}
				return []string{"open"}, nil
			},
			Tree: func(context.Context) (string, error) { return "", sentinel },
		}
		if _, err := g.Run(ctx, nil); err != sentinel {
			t.Fatalf("treeFailure %v: error = %v", treeFailure, err)
		}
	}
}

func TestGoalCannotQuitOrSkipRemainingCalls(t *testing.T) {
	calls := 0
	rq := &scriptRequester{script: [][]map[string]any{{
		{"type": "function_call", "call_id": "s", "name": "stuck", "arguments": "{\"reason\":\"blocked\",\"affected\":[\"a\"]}"},
		{"type": "function_call", "call_id": "x", "name": "other", "arguments": "{}"},
	}}}
	g := GoalLoop{Round: Round{Definitions: []any{TerminalDefinition(FinishTool), TerminalDefinition("stuck")}}, Requester: rq,
		Goal:  func(context.Context) ([]string, error) { return nil, nil },
		Hooks: Hooks{BeforeCall: func(_ context.Context, _ tools.Call, _ []any) error { calls++; return nil }},
	}
	result, err := g.Run(context.Background(), nil)
	if err != nil || result.Outcome != GoalReached || calls != 2 {
		t.Fatalf("result=%+v calls=%d err=%v", result, calls, err)
	}
}

type goalDefinitionRequester struct {
	t *testing.T
}

func (r goalDefinitionRequester) Request(_ context.Context, req Request) (*provider.Response, []any, error) {
	if len(req.Tools) != 0 {
		r.t.Fatalf("definitions: %#v", req.Tools)
	}
	return &provider.Response{Items: []map[string]any{{"type": "message", "role": "assistant"}}}, req.Input, nil
}

func TestGoalDefinitions(t *testing.T) {
	g := GoalLoop{Round: Round{Definitions: []any{TerminalDefinition(FinishTool), TerminalDefinition("stuck")}}, Requester: goalDefinitionRequester{t}, Goal: func(context.Context) ([]string, error) { return nil, nil }}
	if result, err := g.Run(context.Background(), nil); err != nil || result.Outcome != GoalReached {
		t.Fatalf("result=%+v err=%v", result, err)
	}
}

func TestGoalErrorPaths(t *testing.T) {
	sentinel := errors.New("sentinel")
	ctx := context.Background()
	g := GoalLoop{Goal: func(context.Context) ([]string, error) { return []string{"open"}, nil }, Tree: func(context.Context) (string, error) { return "tree", nil }, Diff: func(context.Context) (string, error) { return "", sentinel }}
	if _, err := g.Resume(ctx); err != sentinel {
		t.Fatalf("diff error: %v", err)
	}
	g.Requester = errorGoalRequester{sentinel}
	if _, err := g.Run(ctx, nil); err != sentinel {
		t.Fatalf("requester error: %v", err)
	}
	g.Hooks.BeforeRequest = func(context.Context, []any) error { return sentinel }
	if _, err := g.Run(ctx, nil); err != sentinel {
		t.Fatalf("hook error: %v", err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := g.Resume(cancelled); err != context.Canceled {
		t.Fatalf("context error: %v", err)
	}
}

type errorGoalRequester struct{ err error }

func (r errorGoalRequester) Request(context.Context, Request) (*provider.Response, []any, error) {
	return nil, nil, r.err
}

func TestGoalProgress(t *testing.T) {
	for _, tc := range []struct {
		name    string
		turns   []string
		trees   string
		reached bool
	}{
		{"reading", []string{"read", "read", "read", "read", "read", "write"}, "aaaaab", true},
		{"no action", []string{"read", "text", "text", "text", "text"}, "aaaaa", false},
		{"unsolicited exits", []string{"stuck", "finish", "read", "write"}, "aaab", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rq := &scriptRequester{}
			for i, turn := range tc.turns {
				items := call(turn)
				if turn == "read" {
					items[0]["arguments"] = fmt.Sprintf(`{"path":"%d"}`, i)
				}
				if turn == "text" {
					items = prose("done")
				}
				rq.script = append(rq.script, items)
			}
			n := 0
			g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) {
				n++
				if tc.reached && n == len(tc.turns) {
					return nil, nil
				}
				return []string{"open"}, nil
			}, Tree: func(context.Context) (string, error) { return string(tc.trees[n-1]), nil }, Diff: func(context.Context) (string, error) { return "", nil }}
			got, err := g.Run(context.Background(), nil)
			want := GoalUnchanged
			if tc.reached {
				want = GoalReached
			}
			if err != nil || got.Outcome != want || got.Turns != len(tc.turns) || n != got.Turns {
				t.Fatalf("%+v checks=%d err=%v", got, n, err)
			}
			if !tc.reached && !reflect.DeepEqual(got.Unmet, []string{"open"}) {
				t.Fatal(got.Unmet)
			}
			if tc.name == "no action" && got.Conversations != 2 {
				t.Fatalf("conversations got %d want 2", got.Conversations)
			}
		})
	}
}

func TestGoalRecoveryBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name          string
		turns         []string
		trees         []string
		failures      [][]string
		conversations int
	}{
		{"ordered failures restart inactivity", []string{"text", "text", "text", "text", "text", "text", "text"}, []string{"a", "a", "a", "a", "a", "a", "a"}, [][]string{{"A", "B"}, {"A", "B"}, {"B", "A"}, {"B", "A"}, {"B", "A"}, {"B", "A"}, {"B", "A"}}, 2},
		{"edit conversation does not restore recovery", []string{"text", "text", "text", "text", "text", "text", "text", "text"}, []string{"a", "a", "a", "b", "a", "b", "a", "b"}, [][]string{{"A"}, {"A"}, {"A"}, {"A"}, {"A"}, {"A"}, {"A"}, {"A"}}, 3},
		{"exit claims do not act", []string{"text", "finish", "stuck", "finish", "stuck"}, []string{"a", "a", "a", "a", "a"}, [][]string{{"A"}, {"A"}, {"A"}, {"A"}, {"A"}}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rq := &scriptRequester{}
			for _, turn := range tc.turns {
				if turn == "text" {
					rq.script = append(rq.script, prose("done"))
				} else {
					rq.script = append(rq.script, call(turn))
				}
			}
			n := 0
			g := GoalLoop{Requester: rq, Intent: "intent", Goal: func(context.Context) ([]string, error) {
				if n >= len(tc.failures) {
					t.Fatal("unexpected goal check")
				}
				v := tc.failures[n]
				n++
				return v, nil
			}, Tree: func(context.Context) (string, error) { return tc.trees[n-1], nil }, Diff: func(context.Context) (string, error) { return "diff", nil }}
			result, err := g.Run(context.Background(), []any{userMsg("start")})
			if err != nil || result.Outcome != GoalUnchanged || result.Turns != len(tc.turns) || result.Conversations != tc.conversations || !reflect.DeepEqual(result.Unmet, tc.failures[len(tc.failures)-1]) {
				t.Fatalf("result %+v, error %v", result, err)
			}
		})
	}
}

func TestGoalNewStatesNeverStall(t *testing.T) {
	for _, turn := range []string{"write_file", "shell"} {
		t.Run(turn, func(t *testing.T) {
			const turns = 10
			rq := &scriptRequester{}
			for range turns {
				rq.script = append(rq.script, call(turn))
			}
			n := 0
			g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) {
				n++
				if n == turns {
					return nil, nil
				}
				return []string{"open"}, nil
			}, Tree: func(context.Context) (string, error) { return fmt.Sprint("tree", n), nil }, Diff: func(context.Context) (string, error) { return "", nil }}
			got, err := g.Run(context.Background(), nil)
			if err != nil || got.Outcome != GoalReached || got.Turns != turns || got.Conversations != 1 {
				t.Fatalf("%+v err=%v", got, err)
			}
		})
	}
}

func TestGoalOscillationStalls(t *testing.T) {
	rq := &scriptRequester{}
	trees := "ababab"
	for range trees {
		rq.script = append(rq.script, call("write_file"))
	}
	n := 0
	g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) { n++; return []string{"open"}, nil }, Tree: func(context.Context) (string, error) { return string(trees[n-1]), nil }, Diff: func(context.Context) (string, error) { return "", nil }}
	got, err := g.Run(context.Background(), nil)
	if err != nil || got.Outcome != GoalUnchanged || got.Turns != 6 || got.Conversations != 2 {
		t.Fatalf("%+v err=%v", got, err)
	}
}

func fixtureGoal(turns int) Goal {
	return func(context.Context) ([]string, error) {
		turns--
		if turns > 0 {
			return []string{"complete fixture"}, nil
		}
		return nil, nil
	}
}

func runFixture(turns int, ctx context.Context, rd Round, input []any, rq Requester, h Hooks) (Result, error) {
	g := GoalLoop{Round: rd, Requester: rq, Hooks: h, Goal: fixtureGoal(turns)}
	var last Result
	_, err := g.run(ctx, input, nil, "", false, &last)
	if err != nil {
		return Result{}, err
	}
	return last, nil
}
func TestMissingGoal(t *testing.T) {
	g := GoalLoop{}
	if _, err := g.Run(context.Background(), nil); err != missingGoal {
		t.Fatal(err)
	}
	if _, err := g.Resume(context.Background()); err != missingGoal {
		t.Fatal(err)
	}
}

type interruptRequester struct{ s *sys.Session }

func (r interruptRequester) Request(ctx context.Context, _ Request) (*provider.Response, []any, error) {
	r.s.Interrupt("SIGINT")
	return nil, nil, ctx.Err()
}

func TestGoalInterrupt(t *testing.T) {
	s := sys.New()
	g := GoalLoop{Requester: interruptRequester{s}, Goal: func(context.Context) ([]string, error) {
		t.Fatal("checked goal after interrupt")
		return nil, nil
	}}
	for _, stage := range []string{"during request", "before run", "before resume"} {
		var err error
		if stage == "before resume" {
			_, err = g.Resume(s.Context())
		} else {
			_, err = g.Run(s.Context(), nil)
		}
		var in *sys.Interrupted
		if !errors.As(err, &in) || in.ExitCode() != 130 {
			t.Errorf("%s: got %v (%T), want SIGINT exit 130", stage, err, err)
		}
	}
}
