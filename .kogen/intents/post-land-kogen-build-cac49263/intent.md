# Fit the prose request test to older kogen-build

Slug: post-land-kogen-build-cac49263
Model: not applicable — one scripted test builder changes and no product state does
Acceptance:
- .kogen/intents/post-land-kogen-build-cac49263/acceptance.feature
- features/steps/post-land-kogen-build-cac49263__steps.js

The post-land check of `kogen` `main` (base `a526f391c1122b6f19f11cac2d971643a89ccc44`) with `kogen-build` commit `cac49263a8ef64ebdc4f43ea840c932878a8010f` (`cac49263a8ef`) failed on host `mac-studio`, failure-signature `2a58fb8961fb`, in `TestKnowledgeStudioRules` / `TestKnowledgeStudioRules/prose_request_as_intent`:

```text
--- FAIL: TestKnowledgeStudioRules (0.00s)
--- FAIL: TestKnowledgeStudioRules/prose_request_as_intent (13.14s)
FAIL
FAIL	kogen	295.969s
```

Cause: in `cli/knowledge_studio_rules_test.go` the scripted builder of `prose_request_as_intent` always writes the Intent's `acceptance.feature`. At `cac49263a8ef` a request Intent's builder is not asked for scenarios, and the Build stops with `baseline_changed`. The `kogen-build` commit that `cli/go.mod` pins is newer: it asks for them under the heading `# Scenarios and model to write` and refuses a Build without one.

Outcome: `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass on `kogen` `main` with `kogen-build` `cac49263a8ef`, and keep passing with the pinned commit. Only the test's scripted builder changes: it writes `acceptance.feature` when the builder request asks for scenarios and writes only `app.txt` otherwise. The rest of the test's assertions stay. `cli/go.mod`, `cli/go.sum`, product code and the living spec do not change.

## Decisions
- Keep cli/go.mod and cli/go.sum unchanged on kogen-build f86c1b9fb1a0, which already contains the landed commit cac49263a8ef; kogen main is not moved back to the older commit (decision: D1, round 1) (evidence: cli/go.mod) (assumption: git in the sibling kogen-build checkout showed cac49263a8ef to be an ancestor of f86c1b9fb1a0; the full suite was not run with cac49263a8ef during shaping) (source: request)
- Fix the incompatibility in kogen's prose_request_as_intent test: its scripted builder writes acceptance.feature only when the builder request holds the heading "# Scenarios and model to write"; kogen-build is not at fault and kogen's living spec does not change (decision: D2, round 1) (evidence: cli/knowledge_studio_rules_test.go) (assumption: A scratch copy showed the unchanged test failing with cac49263a8ef (baseline_changed) and the changed test passing with both pins) (source: request)

## Source comparison
- addressed: investigate why `kogen` `main` fails with `cac49263a8ef`; the cause above.
- addressed: fix in `kogen` (`cli/go.mod`, `cli/go.sum`, tests and living spec if needed); only the test needs a change (D1, D2).
- addressed: report blocked if the fault is in `kogen-build`; it is not (D2).
- addressed: pass with `kogen-build` `cac49263a8ef`; acceptance.feature runs the failing test with that pin and with the repository pin, and the configured checks run `go build ./...` and `sh test/suite.sh`.
- omitted: the failing log file on `mac-studio` is not in the checkout; the excerpt above is its evidence.

## Tests
- the prose request Build lands with `kogen-build` at `cac49263a8ef` and at the pinned commit: update `TestKnowledgeStudioRules/prose_request_as_intent` in `cli/knowledge_studio_rules_test.go` (regression)

## Feasibility
- none
