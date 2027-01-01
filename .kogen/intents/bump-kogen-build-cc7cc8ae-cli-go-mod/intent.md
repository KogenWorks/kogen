# Bump kogen-build to cc7cc8ae

Slug: bump-kogen-build-cc7cc8ae-cli-go-mod
Model: not applicable — a dependency version bump adds no state to this repository
Acceptance:
- .kogen/intents/bump-kogen-build-cc7cc8ae-cli-go-mod/acceptance.feature
- features/steps/bump-kogen-build-cc7cc8ae-cli-go-mod__steps.js

`kogen` builds against `kogen-build` commit `cc7cc8ae` (`cc7cc8aeb8c6ab7f3bdf70b27c0b81e277af4566`, `2027-01-01T15:08:40Z`). In `cli/go.mod` and `cli/go.sum`, `github.com/KogenAI/kogen-build` moves from `v0.0.0-20261230204357-f86c1b9fb1a0` to `v0.0.0-20270101150840-cc7cc8aeb8c6`, and `cd cli && go test ./...` passes.

This change edits protected file cli/go.mod: the request requires the new kogen-build version there.
This change edits protected file cli/go.sum: the request requires it to be updated by go mod tidy.

## Decisions
- `cli/go.mod` requires `github.com/KogenAI/kogen-build v0.0.0-20270101150840-cc7cc8aeb8c6`; no other requirement changes (evidence: cli/go.mod) (source: request)
- `cli/go.sum` is exactly what `go mod tidy` in `cli/` writes, with no leftover diff; this also removes the many stale checksum lines the file holds today (evidence: cli/go.sum) (source: request)
- The new kogen-build leaves the Intent's `.kogen/intents/<slug>/` directory out of the landed commit, so it stays uncommitted in the checkout; this repository's tests, spec scenarios and docs that say otherwise are updated to that behavior (evidence: cli/consumes/kogen-build/build_test.go; spec/features/07-committing.feature; docs/getting-started.md) (source: request)
- If the built Intent's directory is already tracked at HEAD, the new kogen-build's landed commit removes it; this comes with the requested commit and kogen adds no workaround (assumption: the upstream behavior of cc7cc8ae is wanted as it is) (source: request)
- Update these expectations and nothing looser: in `cli/consumes/kogen-build`, the status after a landed Build is `?? .kogen/intents/` and the correction commit holds no Intent files; in `cli/buildprogram/satisfied_rebuild_test.go`, the outside implementation commit must not track the built Intent's directory, so `already present` is still proven; in `cli/buildprogram/k_reviewretry_cli_test.go` and `cli/buildprogram/k_review_verdict_strand_test.go`, the expected committed tree excludes the built Intent's directory (evidence: cli/buildprogram/satisfied_rebuild_test.go) (source: request)
- In `spec/features/07-committing.feature` the new commit's exact path list drops the two `.kogen/intents/is-even/` paths, and the sentence in `docs/getting-started.md` saying the landed commit holds the Intent files is corrected (evidence: spec/features/07-committing.feature; docs/getting-started.md) (source: request)
- `cli/third_party/kogen-loop` and `cli/loop-pin.json` stay unchanged (evidence: cli/go.mod) (source: request)

## Source comparison
- Acceptance 1 (go.mod version): addressed by the first Then step.
- Acceptance 2 (go.sum through `go mod tidy`, no leftover diff): addressed by the `go mod tidy -diff` step.
- Acceptance 3 (`cd cli && go test ./...`): the scenario runs the `./consumes/...` tests and compiles every test package; the full command is covered by the configured `suite` check, which runs `go test -race -count=1 ./...` in `cli/` because `cli/go.mod` changes.
- Observed while shaping: with only the version bumped and tidied, tests in `cli/consumes/kogen-build` and `cli/buildprogram` fail on the Intent files leaving the commit. The root `kogen` package was not run; fix any failure there or in the spec scenarios that the new behavior causes the same way.

## Tests
- kogen requires the new kogen-build with a tidy go.sum: the acceptance scenario of this Intent (scenario)
- A landed Build's commit leaves out the Intent directory: update `cli/consumes/kogen-build/build_test.go` and `cli/consumes/kogen-build/correction_test.go` (integration)
- A satisfied rebuild and a resumed review keep their outcome without the Intent directory in the commit: update `cli/buildprogram/satisfied_rebuild_test.go`, `cli/buildprogram/k_reviewretry_cli_test.go` and `cli/buildprogram/k_review_verdict_strand_test.go` (integration)
- The installed command's commit holds only the change: update `spec/features/07-committing.feature` (scenario)
- `go test ./...` passes in `cli/`: the configured `suite` check (existing)

## Feasibility
- none
