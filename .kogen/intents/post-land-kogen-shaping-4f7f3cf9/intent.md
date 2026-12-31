# Verify main with kogen-shaping 4f7f3cf9575b

Slug: post-land-kogen-shaping-4f7f3cf9
Model: not applicable — a verification of an already adopted component commit, without new state
Acceptance:
- .kogen/intents/post-land-kogen-shaping-4f7f3cf9/acceptance.feature
- features/steps/post-land-kogen-shaping-4f7f3cf9__steps.js

`go build ./...`, `go vet ./...` and `sh test/suite.sh` must pass on `kogen` `main` with `kogen-shaping` `4f7f3cf9575b0441f330f8e3e37573a1500d13c1`.

`main` already meets this. The failures were seen at `87fe2477ae0c5ad6cbb29171f81352a41fe89c27`. The later commit `02ace689` moved `cli/go.mod` to `kogen-shaping` `a3286dc2d4a5`, which contains `4f7f3cf9575b`, and taught the test stand-in models to answer the title check. The fault was in `kogen`, not in `kogen-shaping`.

The Build adds only this Intent's acceptance. It changes no product code, test, living spec, `cli/go.mod` or `cli/go.sum`, and does not move the pin back to `4f7f3cf9575b`.

The scenarios are expected to pass before the Build, because the requested outcome is already delivered.

## Proof size
The acceptance command has a 120-second limit, and running every reported test and scenario exceeds it on a loaded host. The acceptance therefore runs a sample: `TestKnowledgeStudioRules` and two installed shaping scenarios. The configured `suite` check (`sh test/suite.sh`) runs every reported test and scenario, `TestProtectedFileEditsE2E` included.

## Decisions
- Keep the kogen-shaping requirement at v0.0.0-20261231013649-a3286dc2d4a5, a later commit that contains 4f7f3cf9575b, and change no product code, test, living spec, cli/go.mod or cli/go.sum: main already carries the fix in commit 02ace689 (decision: D1, round 1) (evidence: cli/go.mod) (assumption: In this shaping at f502e8cc, git showed 4f7f3cf9575b as an ancestor of a3286dc2d4a5; go build, go vet, the two named Go tests and 13 of the listed installed scenarios passed. The whole suite was not run here and the named log was not present on the shaping host) (source: request)
- The fault is not in kogen-shaping, so no blocked report is made: the incompatibility was in kogen and is fixed there (decision: D2, round 1) (evidence: cli/protected_edits_e2e_test.go; cli/knowledge_studio_rules_test.go) (source: request)

## Source comparison
- addressed: investigate why `main` fails; the cause is described above.
- addressed: fix in `kogen`; already landed in `02ace689`, so nothing more is edited.
- addressed: build, vet and suite pass; acceptance.feature and the configured checks.
- superseded: "with kogen-shaping 4f7f3cf9575b" is met by the later pinned commit that contains it.

## Request evidence

```text
Post-land check of kogen main (87fe2477ae0c), host macbook-pro
Component: kogen-shaping
Landed commit: 4f7f3cf9575b0441f330f8e3e37573a1500d13c1 (4f7f3cf9575b)
kogen main base: 87fe2477ae0c5ad6cbb29171f81352a41fe89c27
failure-signature: 1a68e6f3e47e

TestProtectedFileEditsE2E
TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance
TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle
TestProtectedFileEditsE2E/go_module_breaking_pin_move
TestProtectedFileEditsE2E/go_module_pin_move
TestKnowledgeStudioRules
TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed
TestKnowledgeStudioRules/fresh_attempt_fetches_r2

--- FAIL: TestProtectedFileEditsE2E (0.04s)
--- FAIL: TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance (2.69s)
--- FAIL: TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle (2.81s)
--- FAIL: TestProtectedFileEditsE2E/go_module_breaking_pin_move (2.93s)
--- FAIL: TestProtectedFileEditsE2E/go_module_pin_move (2.94s)
--- FAIL: TestKnowledgeStudioRules (0.00s)
--- FAIL: TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed (1.71s)
--- FAIL: TestKnowledgeStudioRules/fresh_attempt_fetches_r2 (0.84s)
FAIL
FAIL	kogen	119.424s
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
15) The five-minute probe policy produces a real timeout and cleanup through a contracted-deadline driver # ../../spec/features/02-shaping.feature:442
```

## Tests
- kogen builds and vets with the adopted kogen-shaping: the configured compile and suite checks (existing)
- the protected-edit flows work with the adopted kogen-shaping: TestProtectedFileEditsE2E in cli/protected_edits_e2e_test.go (existing)
- the Studio rules shaping flows work with the adopted kogen-shaping: TestKnowledgeStudioRules in cli/knowledge_studio_rules_test.go (existing)
- the installed shaping scenarios work with the adopted kogen-shaping: spec/features/02-shaping.feature and spec/features/01-project-setup.feature, run by sh test/suite.sh (existing)

## Feasibility
- none
