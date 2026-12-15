package loop

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-loop/provider"
)

type roleRecordingRequester struct {
	*scriptRequester
	models []string
}

func (r *roleRecordingRequester) Request(ctx context.Context, req Request) (*provider.Response, []any, error) {
	r.models = append(r.models, req.Role.Model)
	return r.scriptRequester.Request(ctx, req)
}

func TestGoalRepeatedNoOpWrites(t *testing.T) {
	for _, tc := range []struct {
		name    string
		blocker bool
	}{
		{"write and finish", false},
		{"blocker write and finish", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rq := &scriptRequester{}
			for i := 0; i < 5; i++ {
				var turn []map[string]any
				if tc.blocker {
					turn = append(turn, call("report_blocker")...)
				}
				turn = append(turn, call("write_file")...)
				turn = append(turn, call("finish")...)
				rq.script = append(rq.script, turn)
			}
			g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) { return []string{"first", "second"}, nil }, Tree: func(context.Context) (string, error) { return "tree", nil }, Diff: func(context.Context) (string, error) { return "", nil }}
			got, err := g.Run(context.Background(), nil)
			if err != nil || got.Outcome != GoalUnchanged || got.Turns != 5 || got.Conversations != 2 || !reflect.DeepEqual(got.Unmet, []string{"first", "second"}) {
				t.Fatalf("got %+v, error %v; want unchanged after five turns and two conversations", got, err)
			}
		})
	}
}

func TestGoalRepeatedWriteObservations(t *testing.T) {
	for _, tc := range []struct {
		name              string
		trees             []string
		failures          [][]string
		wantConversations int
		stronger          bool
	}{
		{"changed tree", []string{"a", "a", "b", "b", "b", "b"}, [][]string{{"A"}, {"A"}, {"A"}, {"A"}, {"A"}, {"A"}}, 2, false},
		{"ordered failures", []string{"a", "a", "a", "a", "a", "a"}, [][]string{{"A", "B"}, {"A", "B"}, {"B", "A"}, {"B", "A"}, {"B", "A"}, {"B", "A"}}, 2, false},
		{"new best", []string{"a", "a", "a", "a", "a", "a", "a", "a"}, [][]string{{"A", "B"}, {"A", "B"}, {"A", "B"}, {"A"}, {"A"}, {"A"}, {"A"}, {"A"}}, 3, false},
		{"stronger", []string{"a", "a", "a", "a", "a"}, [][]string{{"A"}, {"A"}, {"A"}, {"A"}, {"A"}}, 3, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rq := &roleRecordingRequester{scriptRequester: &scriptRequester{}}
			for range tc.trees {
				rq.script = append(rq.script, call("write_file"))
			}
			n := 0
			g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) { v := tc.failures[n]; n++; return v, nil }, Tree: func(context.Context) (string, error) { return tc.trees[n-1], nil }, Diff: func(context.Context) (string, error) { return "", nil }}
			if tc.stronger {
				g.Stronger = &provider.Role{Model: "stronger"}
			}
			got, err := g.Run(context.Background(), nil)
			if err != nil || got.Outcome != GoalUnchanged || got.Turns != len(tc.trees) || got.Conversations != tc.wantConversations || !reflect.DeepEqual(got.Unmet, tc.failures[len(tc.failures)-1]) {
				t.Fatalf("got %+v, error %v; want unchanged after %d turns and %d conversations", got, err, len(tc.trees), tc.wantConversations)
			}
			if tc.stronger && !reflect.DeepEqual(rq.models, []string{"", "", "", "", "stronger"}) {
				t.Fatalf("request models: %v", rq.models)
			}
		})
	}
}

func TestGoalRepeatedWritesThenInvestigationAndRepair(t *testing.T) {
	rq := &scriptRequester{}
	for i, turn := range []string{"write_file", "write_file", "write_file", "read_file", "read_file", "read_file", "write_file", "write_file"} {
		items := call(turn)
		if turn == "read_file" {
			items[0]["arguments"] = fmt.Sprintf(`{"path":"%d"}`, i)
		}
		rq.script = append(rq.script, items)
	}
	n := 0
	g := GoalLoop{Requester: rq, Goal: func(context.Context) ([]string, error) {
		n++
		if n == 8 {
			return nil, nil
		}
		return []string{"open"}, nil
	}, Tree: func(context.Context) (string, error) { return "tree", nil }, Diff: func(context.Context) (string, error) { return "", nil }}
	got, err := g.Run(context.Background(), nil)
	if err != nil || got.Outcome != GoalReached || got.Turns != 8 || got.Conversations != 2 {
		t.Fatalf("got %+v, error %v; want reached after eight turns and two conversations", got, err)
	}
}
