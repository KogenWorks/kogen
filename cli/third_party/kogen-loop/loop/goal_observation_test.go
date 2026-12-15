package loop

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/KogenAI/kogen-loop/tools"
)

func TestGoalObservationCycle(t *testing.T) {
	for _, tc := range []struct {
		name    string
		repair  bool
		turns   int
		outcome GoalOutcome
	}{
		{"repeated reads", false, 6, GoalUnchanged},
		{"repair after recovery", true, 5, GoalReached},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for _, name := range []string{"A", "B"} {
				if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0600); err != nil {
					t.Fatal(err)
				}
			}
			rq := &scriptRequester{}
			for i := 0; i < tc.turns; i++ {
				name, args := "read_file", fmt.Sprintf(`{"path":"%c"}`, 'A'+i%2)
				if tc.repair && i == 4 {
					name, args = "write_file", `{"path":"A","content":"fixed"}`
				}
				rq.script = append(rq.script, []map[string]any{{"type": "function_call", "name": name, "arguments": args, "call_id": fmt.Sprint(i)}})
			}
			checks := 0
			g := GoalLoop{Requester: rq, Intent: "repair", Round: Round{Tools: &tools.Tools{Root: root, Enabled: []string{"read_file", "write_file"}}}, Diff: func(context.Context) (string, error) { return "diff", nil }, Goal: func(context.Context) ([]string, error) {
				checks++
				b, err := os.ReadFile(filepath.Join(root, "A"))
				if err != nil {
					return nil, err
				}
				if string(b) == "fixed" {
					return nil, nil
				}
				return []string{"first", "second"}, nil
			}}
			result, err := g.Run(context.Background(), nil)
			if err != nil || result.Outcome != tc.outcome || result.Turns != tc.turns || result.Conversations != 2 || checks != tc.turns {
				t.Fatalf("result %+v checks %d error %v", result, checks, err)
			}
			if !tc.repair && !reflect.DeepEqual(result.Unmet, []string{"first", "second"}) {
				t.Fatalf("unmet %v", result.Unmet)
			}
		})
	}
}

func TestGoalObservationProgress(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"A", "B", "C"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rq := &scriptRequester{}
	// A known pair in reverse order is inactive; adding C to the next batch is progress.
	for i, batch := range [][]string{{"A", "B"}, {"B", "A"}, {"A", "C"}, {"C", "A"}, {"A", "C"}, {"C", "A"}, {"A", "C"}} {
		var items []map[string]any
		for j, name := range batch {
			items = append(items, map[string]any{"type": "function_call", "name": "read_file", "arguments": fmt.Sprintf(`{"path":%q}`, name), "call_id": fmt.Sprintf("%d-%d", i, j)})
		}
		rq.script = append(rq.script, items)
	}
	checks := 0
	g := GoalLoop{Requester: rq, Intent: "repair", Round: Round{Tools: &tools.Tools{Root: root, Enabled: []string{"read_file"}}}, Goal: func(context.Context) ([]string, error) { checks++; return []string{"first", "second"}, nil }}
	result, err := g.Resume(context.Background())
	if err != nil || result.Outcome != GoalUnchanged || result.Turns != 7 || result.Conversations != 2 || checks != 8 || !reflect.DeepEqual(result.Unmet, []string{"first", "second"}) {
		t.Fatalf("result %+v checks %d error %v", result, checks, err)
	}
}
