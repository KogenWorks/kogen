package loop

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/KogenAI/kogen-loop/provider"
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
	diff, err := g.Diff(ctx)
	if err != nil {
		return nil, err
	}
	return []any{map[string]any{"role": "user", "content": g.Intent + "\n\nDiff so far:\n" + diff + "\n\n" + goalFeedback(unmet)}}, nil
}

func (g *GoalLoop) Run(ctx context.Context, input []any) (GoalResult, error) {
	return g.run(ctx, input, nil, "", false)
}

func (g *GoalLoop) Resume(ctx context.Context) (GoalResult, error) {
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
	tree, err := g.Tree(ctx)
	if err != nil {
		return GoalResult{}, err
	}
	input, err := g.fresh(ctx, unmet)
	if err != nil {
		return GoalResult{}, err
	}
	return g.run(ctx, input, slices.Clone(unmet), tree, true)
}

type goalRequester struct {
	requester Requester
	input     []any
	turns     *int
}

func (r *goalRequester) Request(ctx context.Context, req Request) (*provider.Response, []any, error) {
	if r.input != nil {
		req.Input = r.input
		r.input = nil
	}
	*r.turns++
	return r.requester.Request(ctx, req)
}

func (g *GoalLoop) run(ctx context.Context, input []any, previous []string, tree string, baseline bool) (GoalResult, error) {
	rd := g.Round
	rd.Terminal = nil
	rd.Definitions = slices.DeleteFunc(slices.Clone(rd.Definitions), func(def any) bool {
		m, ok := def.(map[string]any)
		return ok && (m["name"] == FinishTool || m["name"] == "stuck")
	})
	result := GoalResult{Conversations: 1, Unmet: slices.Clone(previous)}
	best, stalled := len(previous), 0
	idle := false
	recovered := false
	strongerUsed := false
	stop := errors.New("goal conversation complete")
	var action bool
	var writes []string
	seenWrites := map[string]bool{}
	rq := &goalRequester{requester: g.Requester, turns: &result.Turns}
	check := func(ctx context.Context, in []any) error {
		result.Input = in
		unmet, err := g.Goal(ctx)
		if err != nil {
			return err
		}
		if len(unmet) == 0 {
			result.Outcome, result.Unmet = GoalReached, nil
			return stop
		}
		currentTree, err := g.Tree(ctx)
		if err != nil {
			return err
		}
		edited := baseline && tree != currentTree
		sameState := baseline && !edited && slices.Equal(previous, unmet)
		if !sameState {
			clear(seenWrites)
		}
		repeated := false
		if !edited {
			for _, args := range writes {
				if sameState && seenWrites[args] {
					repeated = true
				}
				seenWrites[args] = true
			}
		}
		writes = nil
		progress := !baseline || len(unmet) < best
		if progress {
			best, stalled = len(unmet), 0
		} else if edited || repeated {
			stalled++
		}
		tree, baseline = currentTree, true
		result.Unmet = slices.Clone(unmet)
		inactive := !action && !edited && slices.Equal(previous, unmet)
		previous = result.Unmet
		action = false
		if stalled >= 4 {
			result.Outcome = GoalUnchanged
			return stop
		}
		if inactive && idle {
			if recovered {
				result.Outcome = GoalUnchanged
				return stop
			}
			input, err = g.fresh(ctx, unmet)
			if err != nil {
				return err
			}
			recovered, idle = true, false
			result.Conversations++
			return stop
		}
		idle = inactive
		if (edited || repeated) && (stalled == 2 || stalled == 3 && g.Stronger != nil && !strongerUsed) {
			if stalled == 3 {
				rd.Role = *g.Stronger
				strongerUsed = true
			}
			input, err = g.fresh(ctx, unmet)
			if err != nil {
				return err
			}
			result.Conversations++
			return stop
		}
		feedback := goalFeedback(unmet)
		if idle {
			feedback += "\nUse a tool to investigate or repair the failure."
		} else if stalled >= 1 {
			feedback += "\nNext open item: " + unmet[0]
		}
		input = append(slices.Clone(in), map[string]any{"role": "user", "content": feedback})
		return nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return GoalResult{}, err
		}
		first := true
		hooks := g.Hooks
		hooks.BeforeRequest = func(ctx context.Context, in []any) error {
			if !first {
				if err := check(ctx, in); err != nil {
					return err
				}
				in = input
				rq.input = input
			}
			first = false
			if g.Hooks.BeforeRequest != nil {
				return g.Hooks.BeforeRequest(ctx, in)
			}
			return nil
		}
		hooks.AfterCall = func(ctx context.Context, call tools.Call, out tools.Output, terminal bool, in []any) error {
			if g.Hooks.AfterCall != nil {
				if err := g.Hooks.AfterCall(ctx, call, out, terminal, in); err != nil {
					return err
				}
			}
			if call.Name == "write_file" {
				writes = append(writes, call.Arguments)
			}
			if call.Name != "stuck" && call.Name != FinishTool {
				action = true
			}
			return nil
		}
		res, err := Run(ctx, rd, input, rq, hooks)
		if err != nil && err != stop {
			return GoalResult{}, err
		}
		if err == stop {
			if result.Outcome != "" {
				return result, nil
			}
			continue
		}
		if err := check(ctx, res.Input); err != nil {
			if err != stop {
				return GoalResult{}, err
			}
			if result.Outcome != "" {
				return result, nil
			}
		}
	}
}
