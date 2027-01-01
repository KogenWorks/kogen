# Pin kogen-build at 628057965997

Slug: pin-kogen-build-62805796
Model: not applicable — a dependency pin has no state
Acceptance:
- .kogen/intents/pin-kogen-build-62805796/acceptance.feature
- features/steps/pin-kogen-build-62805796__steps.js

Move the `kogen-build` pin of `kogen` to exactly commit `62805796599797ae85dddb3505e3e962cac356c0`. In `cli`, run `go get github.com/KogenAI/kogen-build@62805796599797ae85dddb3505e3e962cac356c0` and `go mod tidy`. Update the pin, checksums, tests and living spec together in this one Build. The separate check of this component commit with `kogen` `main` has not run yet, so this Build runs the same checks: `go build ./...`, `go vet ./...` and `sh test/suite.sh` must pass on `kogen` `main` with `kogen-build` `628057965997`.

The new version changes one behavior: a Build no longer refuses to commit an added line with a path into a user's home folder when the text files committed at the Build's start already hold a path into a home folder of that user name.

The protected-file edit allowances for `cli/go.mod` and `cli/go.sum` are declared here in `intent.md`:

This change edits protected file cli/go.mod: adopt kogen-build 628057965997.
This change edits protected file cli/go.sum: adopt kogen-build 628057965997.

## Decisions
- `kogen` pins `github.com/KogenAI/kogen-build` at `v0.0.0-20270101183117-628057965997`, the module version of commit `62805796599797ae85dddb3505e3e962cac356c0`. (decision: D1, round 1) (evidence: cli/go.mod) (source: request)
- Only `cli/go.mod` and `cli/go.sum` change: the `kogen-build` interface that `kogen` consumes needs no source or test edit, and no `kogen` spec or doc text states the commit refusal rule that the new version relaxes. (decision: D2, round 1) (evidence: cli/consumes/kogen-build/README.md; spec/features/07-committing.feature) (assumption: In a scratch copy with the new pin, `go build ./...`, `go vet ./...`, `go mod tidy -diff` and `go test ./consumes/kogen-build/...` passed. `sh test/suite.sh` was not run during shaping; the configured `suite` check runs it in the Build.) (source: request)

## Source comparison
- addressed: the exact pin, `go get`, `go mod tidy` and both protected-file allowances (prose above); `go build ./...` and `go vet ./...` (acceptance); `sh test/suite.sh` (configured `suite` check).
- no edit needed: tests and living spec (D2).

## Tests
- `kogen` requires `kogen-build` `628057965997` with its checksums, tidy module files, and passing build and vet: the scenario of this Intent (scenario)
- `kogen` keeps using the `kogen-build` Build, Resume and Recover interface: `cli/consumes/kogen-build` (existing)

## Feasibility
- none
