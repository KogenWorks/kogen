# Adopt kogen-build without compatible endpoints

Slug: release-held-kogen-build-5341c440
Model: not applicable — dependency bump and test provider migration have no state machine
Acceptance:
- .kogen/intents/release-held-kogen-build-5341c440/acceptance.feature
- features/steps/release-held-kogen-build-5341c440__steps.js

Update `cli/go.mod` and `cli/go.sum` to adopt `github.com/KogenAI/kogen-build` `main` (replacing `v0.0.0-20261229173556-0e858a03589d`). Update Kogen tests that run a Build on a removed provider (such as `cli/protected_edits_e2e_test.go`, which writes `provider: openai-compatible` with `base_url`) to use a supported provider while keeping the same assertions and test coverage. Leave tests that call `kogen-loop`'s provider package directly without running a Build unchanged.

This change edits protected file cli/go.mod: adopt kogen-build main.
This change edits protected file cli/go.sum: adopt kogen-build main.

## Decisions
- Adopt `github.com/KogenAI/kogen-build` `main` in `cli/go.mod` and `cli/go.sum`, replacing `v0.0.0-20261229173556-0e858a03589d`. (evidence: cli/go.mod; cli/go.sum) (source: request)
- Migrate `cli/protected_edits_e2e_test.go` from `openai-compatible` with `base_url` to a supported provider backed by a local scripted server, keeping the same assertions and test coverage. (evidence: cli/protected_edits_e2e_test.go) (source: request)
- Keep `cli/loop_chat_streaming_test.go` unchanged because it exercises `kogen-loop`'s provider package directly rather than running a Build. (evidence: cli/loop_chat_streaming_test.go) (source: request)
- Verify full `go build`, `go vet`, and `sh test/suite.sh` through the configured `compile` and `suite` checks, and run fast targeted build, vet, and named-test checks in `acceptance.feature` within the 120-second per-step limit. (evidence: test/suite.sh) (source: request)

## Source comparison
- addressed: "Kogen's build, vet and full test suite pass with kogen-build main" via `acceptance.feature` targeted checks plus configured `compile` and `suite` checks.
- addressed: "No Kogen test depends on a removed provider to run a Build" via `cli/protected_edits_e2e_test.go` migration and `acceptance.feature` scan of `cli/*_test.go`.
- addressed: protected edit declarations for `cli/go.mod` and `cli/go.sum` preserved verbatim.
- omitted: none.

## Tests
- Kogen adopts kogen-build main in cli/go.mod and cli/go.sum: `acceptance.feature` checks the updated `github.com/KogenAI/kogen-build` version and `build/role.go` (scenario)
- Kogen's build, vet and full test suite pass with kogen-build main: configured `compile` and `suite` checks plus `TestProtectedFileEditsE2E` and `TestKnowledgeStudioRules` (existing)
- No Kogen test depends on a removed provider to run a Build: `cli/protected_edits_e2e_test.go` migrated to a supported provider and checked by `acceptance.feature` (regression)

## Feasibility
- none
