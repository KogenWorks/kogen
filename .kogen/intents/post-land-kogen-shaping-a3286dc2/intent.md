# Adopt the landed kogen-shaping commit

Slug: post-land-kogen-shaping-a3286dc2
Model: not applicable — a component version move and matching test stand-ins, without new state
Acceptance:
- .kogen/intents/post-land-kogen-shaping-a3286dc2/acceptance.feature
- features/steps/post-land-kogen-shaping-a3286dc2__steps.js

`kogen` `main` adopts `kogen-shaping` `a3286dc2d4a52d581fb2f56aeb3e8a7d51b9d5ca` so that `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass.

Cause: the new `kogen-shaping` asks a model whether the Intent title is imperative, through the tool `submit_title_check`. Kogen's test stand-in models do not answer it. Shape therefore ends with `shape/title_check_invalid`, or the Studio rules stand-in refuses the request with `no scripted handler for build`. It also rewords the refusal of a title that ends with a period. The fault is not in `kogen-shaping`.

Work to do:

- In `cli`, run `go get github.com/KogenAI/kogen-shaping@a3286dc2d4a52d581fb2f56aeb3e8a7d51b9d5ca`. Do not prune `go.sum`.
- `cli/knowledge_studio_rules_test.go` and `cli/protected_edits_e2e_test.go`: each scripted model answers `submit_title_check` with `{"imperative":true,"why":"starts with an imperative verb"}`.
- `test/acceptance/support/fake-servers.js`: the same answer, handled like the decision check, with zero usage.
- `test/acceptance/fixtures/claude/fake-claude.js`: a `--json-schema` with an `imperative` property gets the same object as structured output, handled like the decision check.
- `spec/features/02-shaping.feature`: the `is-even-title-period` row expects `title: ends with a period`.
- `spec/prose/02-shaping.md` and `spec/features/STEPS.md`: describe the adopted behaviour.

Only the kogen-shaping requirement moves; the other component pins and the vendored loop keep their versions. No test is removed, skipped or loosened.

This change edits protected file cli/go.mod: the request moves the kogen-shaping requirement to the landed commit.
This change edits protected file cli/go.sum: the new kogen-shaping version needs its checksums.
This change edits protected file test/acceptance/support/fake-servers.js: the fake model server must answer the new title check, or the shaping scenarios cannot pass.

## Decisions
- Require kogen-shaping v0.0.0-20261231013649-a3286dc2d4a5 in cli/go.mod and add its two lines to cli/go.sum with go get, keeping the other go.sum lines and every other component version (decision: D1, round 1) (evidence: cli/go.mod) (source: request)
- Fix the incompatibility in kogen, not in kogen-shaping: the new model title check is intended behaviour, so every test stand-in model answers submit_title_check with imperative true, apart from the scripted conversation and with zero usage where usage totals are pinned (decision: D2, round 1) (evidence: cli/knowledge_studio_rules_test.go; cli/protected_edits_e2e_test.go; test/acceptance/support/fake-servers.js; test/acceptance/fixtures/claude/fake-claude.js) (source: request)
- Change the title-period row of the Intent rules scenario to expect the text title: ends with a period (decision: D3, round 1) (evidence: spec/features/02-shaping.feature) (source: request)
- Update the living spec for the adopted behaviour: the imperative title rule in SHP-5, the title of a directly taken request, the setup-repair exception in SHP-2 and the title check stand-in in STEPS.md (decision: D4, round 1) (evidence: spec/prose/02-shaping.md; spec/features/STEPS.md) (source: request)

## Source comparison
- addressed: investigate why `main` fails; the cause paragraph above.
- addressed: fix in `kogen` with `cli/go.mod`, `cli/go.sum`, tests and living spec; Work to do and Decisions.
- addressed: build, vet and suite pass; acceptance.feature and Tests.
- addressed: report blocked if the fault is in `kogen-shaping`; it is not.
- addressed: the log excerpt lists 15 of the failed scenarios; the log holds 33, with the same cause.

## Request evidence

```text
Post-land check of kogen main (a526f391c112), host eu2
Component: kogen-shaping
Landed commit: a3286dc2d4a52d581fb2f56aeb3e8a7d51b9d5ca (a3286dc2d4a5)
kogen main base: a526f391c1122b6f19f11cac2d971643a89ccc44
failure-signature: 1a68e6f3e47e

TestProtectedFileEditsE2E
TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle
TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance
TestProtectedFileEditsE2E/go_module_pin_move
TestProtectedFileEditsE2E/go_module_breaking_pin_move
TestKnowledgeStudioRules
TestKnowledgeStudioRules/fresh_attempt_fetches_r2
TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed

--- FAIL: TestProtectedFileEditsE2E (0.05s)
--- FAIL: TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle (3.74s)
--- FAIL: TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance (3.24s)
--- FAIL: TestProtectedFileEditsE2E/go_module_pin_move (4.13s)
--- FAIL: TestProtectedFileEditsE2E/go_module_breaking_pin_move (3.52s)
--- FAIL: TestKnowledgeStudioRules (0.00s)
--- FAIL: TestKnowledgeStudioRules/fresh_attempt_fetches_r2 (1.28s)
--- FAIL: TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed (3.30s)
FAIL
FAIL	kogen	277.633s
1) Declared local rejection cannot be waived by unchanged product-red acknowledgment # ../../spec/features/02-shaping.feature:22
2) The final shaper repairs observed fixture failure then acknowledges legitimate product red # ../../spec/features/02-shaping.feature:40
3) The generated bridge shapes and builds in a checkout with spaces # ../../spec/features/01-project-setup.feature:289
4) A narrow shaping correction retains earlier feature and step proposals # ../../spec/features/02-shaping.feature:58
5) A complete request from stdin becomes a ready Intent and nothing is approved # ../../spec/features/02-shaping.feature:153
6) An untracked request file inside the project is called out # ../../spec/features/02-shaping.feature:200
7) Intent rules # ../../spec/features/02-shaping.feature:278
8) Shaping may edit an existing step file, which the caller reviews before approval # ../../spec/features/02-shaping.feature:258
9) Answers continue shaping and the decision records its source # ../../spec/features/02-shaping.feature:306
10) All recommended handoff answers continue shaping # ../../spec/features/02-shaping.feature:320
11) A failing Quint invariant goes back to the shaper; after the third failure the Intent is not ready # ../../spec/features/02-shaping.feature:386
12) A feasibility probe runs in a scratch copy, its result is recorded, and the project stays untouched # ../../spec/features/02-shaping.feature:426
13) Warm preparation, the static checks' fresh copy and clean readiness run setup separately and the unchanged card reuses proof # ../../spec/features/02-shaping.feature:466
14) A check written as a subshell passes the tool check before shaping # ../../spec/features/02-shaping.feature:479
15) Shaping formats the files it writes with the project's fixers and leaves other files alone # ../../spec/features/02-shaping.feature:489
```

## Tests
- kogen builds and vets with the landed kogen-shaping: the configured compile and suite checks (existing)
- the protected-edit flows shape with the title check answered: TestProtectedFileEditsE2E in cli/protected_edits_e2e_test.go (integration)
- the Studio rules shaping flows run with the title check answered: TestKnowledgeStudioRules in cli/knowledge_studio_rules_test.go (integration)
- installed shaping works with the title check: spec/features/02-shaping.feature, 01-project-setup.feature, 08-chatgpt.feature and claude-code-full-lineup.feature, run by sh test/suite.sh (scenario)
- a title ending in a period is refused with the new text: the Intent rules outline in spec/features/02-shaping.feature (scenario)

## Feasibility
- In a scratch copy with the pin and the stand-in answers: go build, go vet, the two Go tests and the four feature files passed, 124 of 124 scenarios; the three acceptance scenarios passed in 50 s.
