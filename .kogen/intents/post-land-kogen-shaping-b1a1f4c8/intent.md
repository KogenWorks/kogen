# Adopt kogen-shaping b1a1f4c8ea18

Slug: post-land-kogen-shaping-b1a1f4c8
Model: not applicable — a dependency pin and matching test expectations, with no new state
Acceptance:
- .kogen/intents/post-land-kogen-shaping-b1a1f4c8/acceptance.feature
- features/steps/post-land-kogen-shaping-b1a1f4c8__steps.js

Make `kogen` `main` (base `a62acf351d87c43faa43c5b555b68d6fc8af7c32`) work with `kogen-shaping` commit `b1a1f4c8ea186cb32bf1ef95d2d4f382ba3e5b8f` (`b1a1f4c8ea18`). The post-land check failed on host `eu2` with failure-signature `f916bdedd09d`. Required outcome: `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass on that tree. `go build` and `go vet` run in `cli/`.

This change edits protected file cli/go.mod: select kogen-shaping b1a1f4c8ea18.
This change edits protected file cli/go.sum: record the checksums of kogen-shaping b1a1f4c8ea18.

Reported failures:

```text
1) Init configures an Elixir project and leaves out a check that fails on the committed tree # ../../spec/features/01-project-setup.feature:44
2) A feasibility probe runs in a scratch copy, its result is recorded, and the project stays untouched # ../../spec/features/02-shaping.feature:426
3) The shaping request requires technical discovery # ../../spec/features/02-shaping.feature:502
4) The shaping request requires documentation lookup # ../../spec/features/02-shaping.feature:570
--- FAIL: TestProtectedFileEditsE2E (0.03s)
--- FAIL: TestProtectedFileEditsE2E/attack_shape_forbidden_by_request (0.24s)
--- FAIL: TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance (0.47s)
FAIL
FAIL	kogen	684.247s
```

## What to change

1. In `cli/`, run `go get github.com/KogenAI/kogen-shaping@b1a1f4c8ea186cb32bf1ef95d2d4f382ba3e5b8f`. It selects `v0.0.0-20270101083608-b1a1f4c8ea18` and adds two lines to `cli/go.sum`. Do not run `go mod tidy`.
2. In `cli/protected_edits_e2e_test.go`, subtests `attack_shape_forbidden_by_request` and `attack_shape_contract_review_rejects_unnecessary_allowance`: the new module refuses a request that has `Problem` and `Need` sections but no `Acceptance` section (`request/checks_first_invalid`) before any model request. Write both request files as plain prose without those two headings, keeping the sentences. Keep every assertion.
3. In `spec/features/02-shaping.feature`, replace the prompt sentences the new module no longer sends with the ones it sends:
   - feasibility probe scenario: `mise trust` becomes `trust folders like mise if needed`.
   - technical discovery scenario: keep the first sentence; the second becomes `Trivial local features need no probe, lookup, sweep or paid research.`
   - documentation lookup scenario: the three sentences become `Investigate only material uncertainties (dependencies, protocols, capability assumptions) using read, search, probe or Shape documentation lookup.`, `Retrieve external docs yourself when needed` and `Trivial local features need no probe, lookup, sweep or paid research.`

## Decisions
- Fix the incompatibility in kogen and do not report kogen-shaping blocked: its prompt trim and its early refusal of a request without an Acceptance section are deliberate changes that the old kogen expectations do not match. (decision: D1, round 1) (evidence: cli/protected_edits_e2e_test.go; spec/features/02-shaping.feature) (source: request)
- Select kogen-shaping v0.0.0-20270101083608-b1a1f4c8ea18 and leave every other module version as it is. (decision: D2, round 1) (constraint: add the two go.sum lines without pruning older ones) (evidence: cli/go.mod) (source: request)
- The two protected-edit subtests send plain-prose requests so they still reach the model and test the same refusals. (decision: D3, round 1) (constraint: keep every assertion of both subtests) (evidence: cli/protected_edits_e2e_test.go) (source: request)
- The shaping scenarios assert the sentences the new prompt sends in place of the removed ones. (decision: D4, round 1) (constraint: remove no scenario and no other step) (evidence: spec/features/02-shaping.feature) (source: request)
- Make no change for the Init scenario of spec/features/01-project-setup.feature and keep it in acceptance. (decision: D5, round 1) (evidence: spec/features/01-project-setup.feature) (assumption: the Init failure seen on eu2 is specific to that run, since the scenario passed with the new commit on the shaping host) (source: request)

## Source comparison
- addressed: component `kogen-shaping`, commit `b1a1f4c8ea186cb32bf1ef95d2d4f382ba3e5b8f`, kogen base `a62acf351d87c43faa43c5b555b68d6fc8af7c32`, host `eu2`, signature `f916bdedd09d`; see the opening paragraph.
- addressed: the seven reported failures, quoted above and run by the acceptance scenarios.
- addressed: `cli/go.mod`, `cli/go.sum`, tests and living spec are updated together.
- addressed: `go build ./...` and `go vet ./...` are acceptance steps; `sh test/suite.sh` is the configured `suite` check.
- omitted: the log file on `eu2` was not readable from the shaping host.

## Tests
- The command module builds and vets with the landed commit: the build and vet scenario in acceptance.feature (scenario)
- A forbidden or unnecessary protected edit is still refused: TestProtectedFileEditsE2E in cli/protected_edits_e2e_test.go (integration)
- Shaping sends its probe, discovery and documentation guidance: the three scenarios of spec/features/02-shaping.feature (scenario)
- Init leaves out a failing check: the Init scenario of spec/features/01-project-setup.feature (existing)

## Feasibility
- none
