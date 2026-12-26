# State request shape in shape help and docs

Slug: help-states-request-shape
Model: not applicable — static help text and documentation have no state
Acceptance:
- .kogen/intents/help-states-request-shape/acceptance.feature
- features/steps/help-states-request-shape__steps.js

An agent using Kogen alone must learn from Kogen how to write a request. Today `kogen intent shape --help` only says `file: request, answers or correction`, `docs/getting-started.md` says nothing about what a request contains, and `packaging/README.md` still names the removed `kogen intent refine` command.

- Change the `file` text of the `intent shape` page in `cli/help.go`.
- Add `### Writing a request` under `## 4. Shape` in `docs/getting-started.md`.
- Replace the `kogen intent refine` line in `packaging/README.md`.
- Add `cli/help_request_shape_test.go` with `TestIntentShapeHelpStatesRequestShape`, checking the help text.

## Decisions
- On the Arguments line of `kogen intent shape --help`, after the unchanged `slug: Intent name; `, the `file` text is exactly `file: request, answers or correction, or - for stdin. A request states Problem, Need (including what stays unchanged) and numbered Acceptance checks that fail today.` (decision: D1, round 1) (evidence: cli/help.go) (source: request)
- `### Writing a request` goes at the end of `## 4. Shape`, directly before `## 5. Approve`, so that it holds none of the existing Shape text; it is at most 600 bytes, heading included, and says: the parts Problem, Need (including what stays unchanged) and numbered Acceptance checks that fail today, one problem per request, and to run `kogen intent check-request` before shaping (decision: D2, round 1) (evidence: docs/getting-started.md) (source: request)
- The `kogen intent refine` line of packaging/README.md becomes exactly `kogen intent shape my-feature ../correction.md --revise <full-sha256-from-review-card>`, in the same place and without the old trailing comment; the other commands of that block stay (decision: D3, round 1) (evidence: packaging/README.md; cli/help.go) (source: request)
- Shape behaviour, other help pages and the release file list stay unchanged; no new skill or plugin; earlier Intents are history and unit tests stay green (decision: D4, round 1) (evidence: cli/help.go; packaging/package.sh) (source: request)
- After the Build all three request commands exit 0, check 1 being `test "$(cd cli && go test . -run '^TestIntentShapeHelpStatesRequestShape$' -v | grep -c '^--- PASS')" -eq 1`: the named test in cli/help_request_shape_test.go runs, passes exactly once without being skipped and asserts the whole `file` text; the stage gates run the three commands (decision: D6, round 1) (evidence: test/suite.sh) (revises: D5 because it left the request's check 1 to the suite, where a skipped test would not fail) (source: request)

## Source comparison
- Need 1, the `intent shape` page in `cli/help.go`, the `file` text of `kogen intent shape --help` (starting `file: request, answers or correction`): addressed by D1 and the help scenario.
- Need 2, `docs/getting-started.md`, `## 4. Shape`, `### Writing a request` of at most 600 bytes, `kogen intent check-request`: addressed by D2 and the guide scenario.
- Need 3, `packaging/README.md`, `kogen intent refine` replaced by `kogen intent shape my-feature ../correction.md --revise <full-sha256-from-review-card>`: addressed by D3, the packaging scenario and the one-time proof.
- Need 4, `cli/help_request_shape_test.go` with `TestIntentShapeHelpStatesRequestShape`: addressed by D6 and the Tests section.
- Need 5, unchanged behaviour: addressed by D4.
- Acceptance 1, which must exit 0: `test "$(cd cli && go test . -run '^TestIntentShapeHelpStatesRequestShape$' -v | grep -c '^--- PASS')" -eq 1`. It is the gate of stage `help`. The test does not exist before the Build, so acceptance.feature observes the help text through the built program instead.
- Acceptance 2, which must exit 0: `grep -q '^### Writing a request$' docs/getting-started.md && grep -q 'kogen intent check-request' docs/getting-started.md`. A gate of stage `docs`, also run by the guide scenario.
- Acceptance 3, which must exit 0: `! grep -q 'kogen intent refine' packaging/README.md && grep -q -- '--revise' packaging/README.md`. A gate of stage `docs`, also covered by the packaging scenario and the one-time proof.

## Tests
- The `file` text of the `intent shape` help states what a request contains: `TestIntentShapeHelpStatesRequestShape` in `cli/help_request_shape_test.go` (unit)
- The built program shows that text to the user: the help scenario in acceptance.feature (scenario)
- The getting-started guide explains how to write a request: the guide scenario in acceptance.feature (scenario)
- The packaging README revises with `kogen intent shape` and `--revise`: the packaging scenario in acceptance.feature (scenario)
- Shape behaviour, the other help pages and the release file list stay unchanged: the cli tests, including `cli/help_pages_spec_test.go` and `cli/package_docs_list_test.go` (existing)

## One-time proofs
- packaging README no longer names refine: `! grep -q 'kogen intent refine' packaging/README.md && grep -q -- '--revise' packaging/README.md`

## Stages
```json
{"version":1,"stages":[{"id":"help","title":"Help text","goal":"State the request shape in the intent shape help and add its named test, proven by the request's check 1","checks":["test \"$(cd cli && go test . -run '^TestIntentShapeHelpStatesRequestShape$' -v | grep -c '^--- PASS')\" -eq 1"]},{"id":"docs","title":"Documentation","goal":"Explain how to write a request and replace the removed refine command, proven by the request's checks 2 and 3","checks":["grep -q '^### Writing a request$' docs/getting-started.md && grep -q 'kogen intent check-request' docs/getting-started.md","! grep -q 'kogen intent refine' packaging/README.md && grep -q -- '--revise' packaging/README.md"]}]}
```

## Feasibility
- none
