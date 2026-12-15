package loop

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

type Goal func(ctx context.Context) ([]string, error)

type GoalOutcome string

const (
	GoalReached   GoalOutcome = "reached"
	GoalUnchanged GoalOutcome = "unchanged"
)

type GoalResult struct {
	Outcome       GoalOutcome
	Unmet         []string
	Input         []any
	Turns         int
	Conversations int
}

type GoalLoop struct {
	Round     Round
	Requester Requester
	Hooks     Hooks
	Goal      Goal
	Tree      func(ctx context.Context) (string, error)
	Diff      func(ctx context.Context) (string, error)
	Intent    string
	Stronger  *provider.Role
}

func goalFeedback(unmet []string) string {
	var b strings.Builder
	b.WriteString("Goal not reached. Unmet items:")
	for _, item := range unmet {
		b.WriteString("\n- ")
		b.WriteString(item)
	}
	return b.String()
}

func (g *GoalLoop) fresh(ctx context.Context, unmet []string) ([]any, error) {
	diff, err := observe(ctx, g.Diff)
	if err != nil {
		return nil, err
	}
	return []any{map[string]any{"role": "user", "content": g.Intent + "\n\nDiff so far:\n" + diff + "\n\n" + goalFeedback(unmet)}}, nil
}

func (g *GoalLoop) Run(ctx context.Context, input []any) (GoalResult, error) {
	return g.run(ctx, input, nil, "", false, nil)
}

var missingGoal = errors.New("loop: caller must set GoalLoop.Goal")

func preserveInterrupt(ctx context.Context, err *error) {
	if errors.Is(*err, context.Canceled) {
		var in *sys.Interrupted
		if errors.As(context.Cause(ctx), &in) {
			*err = in
		}
	}
}

func (g *GoalLoop) Resume(ctx context.Context) (_ GoalResult, err error) {
	defer preserveInterrupt(ctx, &err)
	if g.Goal == nil {
		return GoalResult{}, missingGoal
	}
	if err := ctx.Err(); err != nil {
		return GoalResult{}, err
	}
	unmet, err := g.Goal(ctx)
	if err != nil {
		return GoalResult{}, err
	}
	if len(unmet) == 0 {
		return GoalResult{Outcome: GoalReached}, nil
	}
	tree, err := observe(ctx, g.Tree)
	if err != nil {
		return GoalResult{}, err
	}
	input, err := g.fresh(ctx, unmet)
	if err != nil {
		return GoalResult{}, err
	}
	return g.run(ctx, input, slices.Clone(unmet), tree, true, nil)
}

func (g *GoalLoop) run(ctx context.Context, input []any, previous []string, tree string, baseline bool, last *Result) (_ GoalResult, err error) {
	defer preserveInterrupt(ctx, &err)
	if g.Goal == nil {
		return GoalResult{}, missingGoal
	}
	rd := g.Round
	if rd.Tools != nil {
		if rd.Tools.Session == nil {
			t := *rd.Tools
			t.Session = sys.NewWith(os.Environ(), t.Root)
			rd.Tools = &t
		}
		defer custody(rd.Tools.Session)()
		defer rd.Tools.EndShellRound()
	}
	rd.Definitions = slices.DeleteFunc(slices.Clone(rd.Definitions), func(def any) bool {
		m, ok := def.(map[string]any)
		return ok && (m["name"] == FinishTool || m["name"] == "stuck")
	})
	result := GoalResult{Conversations: 1, Unmet: slices.Clone(previous)}
	best, stalled := len(previous), 0
	idle := false
	recovered := false
	strongerUsed := false
	seen := map[string]bool{}
	observed := map[string]bool{}
	if baseline {
		seen[tree+"\x00"+strings.Join(previous, "\x00")] = true
	}
	for {
		if err := ctx.Err(); err != nil {
			return GoalResult{}, err
		}
		res, err := turn(ctx, rd, input, g.Requester, g.Hooks)
		if err != nil {
			return GoalResult{}, err
		}
		result.Turns++
		result.Input = res.Input
		if last != nil {
			*last = res.Result
			last.Requests = result.Turns
		}
		unmet, err := g.Goal(ctx)
		if err != nil {
			return GoalResult{}, err
		}
		if len(unmet) == 0 {
			result.Outcome, result.Unmet = GoalReached, nil
			return result, nil
		}
		currentTree, err := observe(ctx, g.Tree)
		if err != nil {
			return GoalResult{}, err
		}
		edited := baseline && tree != currentTree
		key := currentTree + "\x00" + strings.Join(unmet, "\x00")
		known := seen[key]
		seen[key] = true
		nothingNew := known && (edited || res.write)

		progress := !baseline || len(unmet) < best
		if progress {
			best, stalled = len(unmet), 0
		} else if nothingNew {
			stalled++
		}
		tree, baseline = currentTree, true
		result.Unmet = slices.Clone(unmet)
		newEvidence := false
		for _, obs := range res.observations {
			if obs.name == FinishTool || obs.name == "stuck" || obs.name == "write_file" || obs.name == "replace_text" {
				continue
			}
			encoded, _ := json.Marshal([]any{currentTree, unmet, obs.name, obs.arguments, obs.output})
			if !observed[string(encoded)] {
				newEvidence = true
			}
			observed[string(encoded)] = true
		}
		mutating := false
		for _, obs := range res.observations {
			mutating = mutating || obs.name == "write_file" || obs.name == "replace_text"
		}
		inactive := !mutating && !newEvidence && !edited && slices.Equal(previous, unmet)
		previous = result.Unmet

		if stalled >= 4 {
			result.Outcome = GoalUnchanged
			return result, nil
		}
		if inactive && idle {
			if recovered {
				result.Outcome = GoalUnchanged
				return result, nil
			}
			input, err = g.fresh(ctx, unmet)
			if err != nil {
				return GoalResult{}, err
			}
			recovered, idle = true, false
			result.Conversations++
			continue
		}
		idle = inactive
		if nothingNew && (stalled == 2 || stalled == 3 && g.Stronger != nil && !strongerUsed) {
			if stalled == 3 {
				rd.Role = *g.Stronger
				strongerUsed = true
			}
			input, err = g.fresh(ctx, unmet)
			if err != nil {
				return GoalResult{}, err
			}
			result.Conversations++
			continue
		}
		feedback := goalFeedback(unmet)
		if idle {
			feedback += "\nUse a tool to investigate or repair the failure."
		} else if stalled >= 1 {
			feedback += "\nNext open item: " + unmet[0]
		}
		input = slices.Clone(res.Input)
		for _, call := range res.pending {
			input = append(input, tools.OutputItem(call.CallID(), feedback))
		}
		input = append(input, map[string]any{"role": "user", "content": feedback})
	}
}

func observe(ctx context.Context, read func(context.Context) (string, error)) (string, error) {
	if read == nil {
		return "", nil
	}
	return read(ctx)
}
