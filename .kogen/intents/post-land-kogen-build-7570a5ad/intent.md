# Verify the prose test with kogen-build 7570a5ad

Slug: post-land-kogen-build-7570a5ad
Model: not applicable — no product state changes
Acceptance:
- .kogen/intents/post-land-kogen-build-7570a5ad/acceptance.feature
- features/steps/post-land-kogen-build-7570a5ad__steps.js

The post-land check of `kogen` `main` (a526f391c112, base `a526f391c1122b6f19f11cac2d971643a89ccc44`) with newly landed `kogen-build` commit `7570a5ad02ffcec302b3b420599e9b5dce82edfb` (`7570a5ad02ff`) failed on host `mac-studio`, failure-signature `2a58fb8961fb`, in `TestKnowledgeStudioRules` / `TestKnowledgeStudioRules/prose_request_as_intent`:

```text
--- FAIL: TestKnowledgeStudioRules (0.00s)
--- FAIL: TestKnowledgeStudioRules/prose_request_as_intent (19.43s)
FAIL
FAIL	kogen	332.217s
```

Cause: at that base, the scripted builder of `prose_request_as_intent` in `cli/knowledge_studio_rules_test.go` always wrote the Intent's `acceptance.feature`. With `kogen-build` `7570a5ad02ff` a request Intent's builder is not asked for scenarios, so the Build stopped with `baseline_changed`.

Required outcome: `go build ./...`, `go vet ./...`, and `sh test/suite.sh` pass on `kogen` `main` with `kogen-build` `7570a5ad02ff`.

The known incompatibility is already fixed on `main` after that base: the scripted builder now writes `acceptance.feature` only when the builder request asks for scenarios. The acceptance passes on the unchanged tree. Do not add changes to make it fail first.

The acceptance runs the build, vet and the failing test with `7570a5ad02ff`. The full suite takes longer than an acceptance step may run, so the Build runs `sh test/suite.sh` once itself with `7570a5ad02ff`: in a disposable clone outside the checkout, with `cli/go.mod` and `cli/go.sum` there set to `v0.0.0-20261230115951-7570a5ad02ff`. Commit nothing from that clone. If the suite fails there because of that commit, fix the incompatibility in `kogen` (tests, and the living spec if needed); if none fails, edit no product code, test or spec.

## Decisions
- Make no code change: kogen main already holds the fix for this failure in its prose_request_as_intent test, and kogen-build is not at fault (decision: D1, round 1) (evidence: cli/knowledge_studio_rules_test.go) (assumption: A scratch run showed the test at base a526f391 failing with baseline_changed under kogen-build 7570a5ad02ff, and on the current tree go build, go vet, TestKnowledgeStudioRules and TestProtectedFileEditsE2E passing with that commit; the full suite was not run with it) (source: request)
- Keep cli/go.mod and cli/go.sum on the pinned kogen-build f86c1b9fb1a0; kogen main is not moved back to the older commit 7570a5ad02ff (decision: D2, round 1) (evidence: cli/go.mod) (assumption: git in the sibling kogen-build checkout showed 7570a5ad02ff to be an ancestor of f86c1b9fb1a0) (source: request)

## Source comparison
- addressed: investigate why `kogen` `main` fails with `kogen-build` `7570a5ad02ff`; the cause above.
- addressed: fix the incompatibility in `kogen`; the known one is already fixed on `main` (D1).
- addressed: report blocked if the fault is in `kogen-build`; it is not (D1).
- addressed: `go build ./...`, `go vet ./...`, and `sh test/suite.sh` pass on `kogen` `main` with `kogen-build` `7570a5ad02ff`; acceptance.feature covers build and vet, and the Build runs the suite with that commit as stated above.
- omitted: the failing log file named by the request is not present on the shaping host; the excerpt above is its evidence.

## Tests
- the prose request Build lands with `kogen-build` at `7570a5ad02ff` and at the pinned commit: `TestKnowledgeStudioRules/prose_request_as_intent` in `cli/knowledge_studio_rules_test.go` (existing)

## Feasibility
- none
