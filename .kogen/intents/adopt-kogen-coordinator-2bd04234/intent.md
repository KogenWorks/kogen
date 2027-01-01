# Adopt kogen-coordinator 2bd04234218f

Slug: adopt-kogen-coordinator-2bd04234
Model: not applicable — a dependency pin and one test assertion have no meaningful state
Acceptance:
- .kogen/intents/adopt-kogen-coordinator-2bd04234/acceptance.feature
- features/steps/adopt-kogen-coordinator-2bd04234__steps.js

`KogenWorks/kogen` adopts `kogen-coordinator@2bd04234218f` and resolves the `suite: acceptance` failure at `spec/features/07-committing.feature:101` (`Kogen runs no Git command that rewrites or shares history`).

The failing step is `Then no Kogen git invocation used push, fetch, rebase, merge, cherry-pick, reset, stash, switch, checkout or commit --amend`, reported at `steps/steps.js:47`. The new coordinator runs `reset -q <oid> -- :(literal).kogen/runs/` after `add -A -- .` to keep run files out of the tree it writes. It also runs the same restore without `<oid>` when it commits named paths.

The assertion behind that step is in `test/acceptance/support/handlers.js`; `test/acceptance/steps/steps.js` only binds the sentence and needs no change. Every other `reset`, and every other forbidden command, still fails the check.

This change edits protected file cli/go.mod: it must require the new coordinator version.
This change edits protected file cli/go.sum: it must hold the checksums of the new coordinator version.

## Decisions
- cli/go.mod and cli/go.sum select kogen-coordinator@2bd04234218f (v0.0.0-20261231184929-2bd04234218f); no other component pin changes (decision: D1, round 1) (evidence: cli/go.mod) (source: request)
- Kogen runs no Git command that rewrites or shares history: the history check keeps its step sentence and forbidden list, and accepts only the index restore `reset -q [<oid>] -- :(literal).kogen/runs/` (decision: D2, round 1) (evidence: test/acceptance/support/handlers.js; spec/features/07-committing.feature) (assumption: The two reset forms (with an oid for the snapshot, without one for path commits) come from the coordinator source in the Go module cache, outside the checkout) (source: request)
- The GIT-7 prose in spec/prose/07-committing.md names that path-limited index restore as Kogen's only reset (decision: D3, round 1) (evidence: spec/prose/07-committing.md) (source: request)

## Source comparison
- `kogen-coordinator@2bd04234218f` in `cli/go.mod` and `cli/go.sum`: D1, first scenario.
- Failure at `spec/features/07-committing.feature:101`: D2, both scenarios.
- "Update `spec/features/07-committing.feature:101` and/or `test/acceptance/steps/steps.js` if needed": neither needs an edit; the assertion is in `test/acceptance/support/handlers.js`.
- `cd cli && go test ./...`: Tests.

## Tests
- The pinned coordinator works with the CLI and its consumers: `cd cli && go test ./...` passes (existing)
- GIT-7 holds for a Build with the adopted coordinator: `spec/features/07-committing.feature:101` passes in the acceptance suite (existing)
- The history check accepts only the run folder index restore: the second acceptance scenario (scenario)

## Proof size
No existing step can give the history check a chosen Git invocation, so the step file feeds a one-line log to the suite's own step definition through Cucumber.

## Feasibility
- In a scratch clone with the new pin and the narrowed assertion, both scenarios passed; each of three wrong variants failed at its named step, and the unchanged tree failed both scenarios. (scratch run: about 8 s after packaging)
