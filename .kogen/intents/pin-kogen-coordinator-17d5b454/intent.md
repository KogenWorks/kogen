# Pin kogen-coordinator at 17d5b4544c2e

Slug: pin-kogen-coordinator-17d5b454
Model: not applicable — a dependency pin has no meaningful state
Acceptance:
- .kogen/intents/pin-kogen-coordinator-17d5b454/acceptance.feature
- features/steps/pin-kogen-coordinator-17d5b454__steps.js

Move `kogen` to `kogen-coordinator` commit `17d5b4544c2eef07e602b99a8f3b7d4600da2269`. In `cli`, run `go get github.com/KogenAI/kogen-coordinator@17d5b4544c2eef07e602b99a8f3b7d4600da2269` and `go mod tidy`. `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass on `kogen` `main` with `kogen-coordinator` `17d5b4544c2e`. The request asks that pin, checksums, tests and living spec are updated together in one Build; only the pin and checksums need to change.

This change edits protected file cli/go.mod: adopt kogen-coordinator 17d5b4544c2e.
This change edits protected file cli/go.sum: adopt kogen-coordinator 17d5b4544c2e.

## Decisions
- cli/go.mod and cli/go.sum of kogen move kogen-coordinator to 17d5b4544c2eef07e602b99a8f3b7d4600da2269 (v0.0.0-20270101210550-17d5b4544c2e); no other component pin changes (decision: D1, round 1) (evidence: cli/go.mod; cli/go.sum) (source: request)
- The pin needs no change to kogen source, tests or living spec; Build edits only cli/go.mod and cli/go.sum (decision: D2, round 1) (evidence: test/acceptance/support/handlers.js; spec/features/07-committing.feature) (assumption: A scratch copy with the new pin passed go build, go vet and the kogen-coordinator consumes tests; the request reports that the post-land check of main at 810e2966faff passed with this commit; the full suite was not run during shaping) (source: request)

## Source comparison
- `kogen-coordinator` at `17d5b4544c2eef07e602b99a8f3b7d4600da2269`, `go get` and `go mod tidy` in `cli`: D1, the scenario.
- Protected-file allowances for `cli/go.mod` and `cli/go.sum` in `intent.md`: declared above.
- Pin, checksums, tests and living spec in one Build: D1, D2.
- `go build ./...` and `go vet ./...`: the scenario. `sh test/suite.sh`: the configured `suite` check, see Tests.

## Tests
- The CLI builds and vets with the pinned coordinator: `go build ./...` and `go vet ./...` in `cli` (scenario)
- The CLI, its consumes suites and the living spec keep passing with the pinned coordinator: `sh test/suite.sh`, the configured `suite` check (existing)

## Feasibility
- none
