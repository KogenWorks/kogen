# Accept lean Claude build sessions in tests

Slug: release-held-kogen-executor-d7e84bfc-v2
Model: not applicable — the change updates test assertions and an acceptance step without introducing state transitions
Acceptance:
- .kogen/intents/release-held-kogen-executor-d7e84bfc-v2/acceptance.feature
- features/steps/release-held-kogen-executor-d7e84bfc-v2__steps.js

With `kogen-executor` main `d7e84bfc5224` (Run every build session lean), Claude Code build sessions pass builder constraints via `--system-prompt`, omit `--append-system-prompt`, and no longer prefix stdin prompts with those constraints. Two tests currently fail the release checks against `d7e84bfc5224`:

- `--- FAIL: TestClaudeAdvisoryTargets/build`
- `claude_limits_test.go:140: round 1 missing --append-system-prompt`
- `spec/features/claude-code-full-lineup.feature:68 A fresh reviewer receives authority and candidate but no builder transcript or claims`
- `AssertionError [ERR_ASSERTION]: build invocation 1 prompt lacks Do not edit the protected paths`

Update tests only, leaving `cli/go.mod`, `cli/go.sum` and every other protected file unchanged, so the tests pass with both the pinned `kogen-executor` and `d7e84bfc5224`:

- In `cli/claude_limits_test.go`, `TestClaudeAdvisoryTargets`: when round 1 arguments contain `--system-prompt`, expect the role framing as the `--system-prompt` value and do not expect it in `prompt-1.txt`; otherwise keep the existing check for `--append-system-prompt` and `prompt-1.txt`. Keep every other assertion.
- In `spec/features/claude-code-full-lineup.feature`, replace `fake claude role "build" invocation 1 received a prompt containing "Do not edit the protected paths"` with `fake claude role "build" invocation 1 was instructed "Do not edit the protected paths"`, keeping every other step.
- In `spec/features/STEPS.md`, add `^fake claude role "([^"]*)" invocation (\d+) was instructed "([^"]*)"$` directly after `^fake claude role "([^"]*)" invocation (\d+) received a prompt containing "([^"]*)"$`.
- In `test/acceptance/support/executor-steps.js`, add that step so it passes when the text is in the invocation's `--system-prompt` argument or in its prompt.

## Decisions
- Keep cli/go.mod, cli/go.sum and all other protected files unchanged; update only cli/claude_limits_test.go, spec/features/claude-code-full-lineup.feature, spec/features/STEPS.md and test/acceptance/support/executor-steps.js so tests pass with both the pinned kogen-executor and d7e84bfc5224 (decision: D1, round 1) (constraint: Do not edit cli/go.mod, cli/go.sum or any other protected file) (evidence: cli/claude_limits_test.go; spec/features/claude-code-full-lineup.feature; spec/features/STEPS.md; test/acceptance/support/executor-steps.js) (source: request)
- In TestClaudeAdvisoryTargets of cli/claude_limits_test.go, when round 1 arguments contain --system-prompt, check that the --system-prompt value equals the role framing without requiring the framing in prompt-1.txt; otherwise keep the existing --append-system-prompt and prompt-1.txt checks and every other assertion (decision: D2, round 1) (evidence: cli/claude_limits_test.go) (source: request)
- In spec/features/claude-code-full-lineup.feature replace only the build invocation 1 prompt step with fake claude role "build" invocation 1 was instructed "Do not edit the protected paths", register its pattern directly after the prompt containing pattern in spec/features/STEPS.md, and implement it in test/acceptance/support/executor-steps.js to pass when the text is in the invocation's --system-prompt argument or in its prompt (decision: D3, round 1) (evidence: spec/features/claude-code-full-lineup.feature; spec/features/STEPS.md; test/acceptance/support/executor-steps.js; test/acceptance/steps/steps.js; spec/tools/check.mjs; test/acceptance/fixtures/claude/fake-claude.js) (source: request)

## Source comparison
- Addressed failing release diagnostics (`--- FAIL: TestClaudeAdvisoryTargets/build`, `claude_limits_test.go:140: round 1 missing --append-system-prompt`, `spec/features/claude-code-full-lineup.feature:68 A fresh reviewer receives authority and candidate but no builder transcript or claims`, `AssertionError [ERR_ASSERTION]: build invocation 1 prompt lacks Do not edit the protected paths`): resolved by updating the four test/spec files while leaving `cli/go.mod` and `cli/go.sum` untouched.
- Addressed `cli/claude_limits_test.go`: `TestClaudeAdvisoryTargets` accepts `--system-prompt` framing without requiring it in `prompt-1.txt` and preserves `--append-system-prompt` plus `prompt-1.txt` checks; satisfies `grep -qF -- '"--system-prompt"' cli/claude_limits_test.go`.
- Addressed `spec/features/claude-code-full-lineup.feature`: replaces only the build invocation 1 prompt step with `was instructed "Do not edit the protected paths"`; satisfies `grep -qF 'was instructed "Do not edit the protected paths"' spec/features/claude-code-full-lineup.feature`.
- Addressed `spec/features/STEPS.md`: adds the `was instructed` step pattern directly after the `received a prompt containing` pattern so `spec/tools/check.mjs` passes.
- Addressed `test/acceptance/support/executor-steps.js`: implements the `was instructed` step matching either the invocation's `--system-prompt` argument or its prompt.

## Tests
- `TestClaudeAdvisoryTargets` accepts `--system-prompt` framing without requiring it in `prompt-1.txt` and preserves `--append-system-prompt` plus `prompt-1.txt` checks: update `TestClaudeAdvisoryTargets` in `cli/claude_limits_test.go` (integration)
- `spec/features/claude-code-full-lineup.feature` uses `was instructed` for build invocation 1 and `spec/features/STEPS.md` declares its pattern directly after `received a prompt containing`: run `spec/tools/check.mjs` (regression)
- `test/acceptance/support/executor-steps.js` accepts `was instructed` when the text is in `--system-prompt` or the prompt and rejects when absent: exercise `test/acceptance/support/handlers.js` dispatch and `spec/features/claude-code-full-lineup.feature` (scenario)

## Feasibility
- none
