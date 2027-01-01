# Update kogen-executor to 1ffcf37a

Slug: pin-kogen-executor-1ffcf37a
Model: not applicable — a dependency pin update adds no state to this repository
Acceptance:
- .kogen/intents/pin-kogen-executor-1ffcf37a/acceptance.feature
- features/steps/pin-kogen-executor-1ffcf37a__steps.js

Move the `kogen-executor` pin of `kogen` to exactly commit `1ffcf37a7156c78da4bc12572f7a856f83f4172f`. In `cli`, run `go get github.com/KogenAI/kogen-executor@1ffcf37a7156c78da4bc12572f7a856f83f4172f` and `go mod tidy`. Update the pin, checksums, tests and living spec together in one Build. `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass on `kogen` `main` with `kogen-executor` `1ffcf37a7156`.

This change edits protected file cli/go.mod: adopt kogen-executor 1ffcf37a7156.
This change edits protected file cli/go.sum: adopt kogen-executor 1ffcf37a7156.

## Decisions
- `cli/go.mod` requires `github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156`, commit `1ffcf37a7156c78da4bc12572f7a856f83f4172f`, and `cli/go.sum` is what `go mod tidy` in `cli` writes; no other requirement changes (decision: D1, round 1) (constraint: Run `go get github.com/KogenAI/kogen-executor@1ffcf37a7156c78da4bc12572f7a856f83f4172f` and `go mod tidy` in `cli`) (evidence: cli/go.mod; cli/go.sum) (assumption: A scratch copy of HEAD changed only the kogen-executor lines with these two commands, and go build ./..., go vet ./... and the consumes/kogen-executor tests passed there; sh test/suite.sh was not run while shaping) (source: request)
- No living spec text and no repository test changes for this pin: the upstream change adds `thinking.ClearToolUses` and otherwise changes upstream tests and test support, and the spec names no kogen-executor commit; a test or spec is edited only if a required check fails because of the new pin (decision: D2, round 1) (evidence: cli/assembly_test.go) (assumption: Read from a diff of the two module versions; no caller of ClearToolUses was looked for beyond a text search) (source: request)

## Source comparison
- Component `kogen-executor`, commit, `go get`, `go mod tidy` in `cli`, both protected-file allowances and the three required commands are carried above; the request's note that the post-land check of `kogen` `main` (76aaca28c739) passed with this commit is background only.

## Tests
- `kogen` is pinned to `kogen-executor` `1ffcf37a7156` with tidy checksums: acceptance.feature (scenario)
- The packaged executable holds the pinned components: cli/assembly_test.go (existing)
- What `kogen` consumes from `kogen-executor` still holds: cli/consumes/kogen-executor (existing)
- The whole product passes on the new pin: sh test/suite.sh, the configured `suite` check (existing)

## Feasibility
- none
