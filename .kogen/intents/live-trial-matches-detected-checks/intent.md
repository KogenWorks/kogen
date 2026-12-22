# Match live trial checks to init detection

Slug: live-trial-matches-detected-checks
Model: not applicable — one list in a script, one test and one specification line; no state changes
Acceptance:
- .kogen/intents/live-trial-matches-detected-checks/acceptance.feature
- features/steps/live-trial-matches-detected-checks__steps.js
- features/steps/live-trial-matches-detected-checks__driver/main.go

The live release trial of Kogen on itself stops right after init, because `configure()` in `test/live/projects/kogen.sh` requires a `go-build` check that init's detection does not return. Nothing in the repository runs that function on detected checks, so the drift stayed unseen.

- `configure()` requires only `go-format`, `go-vet` and `go-test`. Remove the `go-build` requirement; add no replacement for it.
- A new Go test, in its own `_test.go` file under `cli/`, takes the checks from `project.Detect` for a tracked `cli/go.mod`, writes them with the setup command and the bundled acceptance runner into a temporary project configuration, and runs `configure()` from `kogen.sh` on it. The pinned `project` package already offers `RenderConfig` and `AcceptanceCommand` for writing that configuration.
- The Go bullet of `SET-10` in `spec/prose/01-project-setup.md` describes the checks as detection returns them: `go-test` is `go test -vet=off ./...` and there is no `go-build`.

The earlier Intent `fix-self-fixture-steps-dir` feeds `configure()` a handwritten configuration with `go-build` and expects a refusal without it. Apply the approved replacements of its feature and its fixture; they remove only that row and that entry.

Unchanged: detection itself, the component pins, `example.sh`, `studio.sh`, `real-use.sh`, `test/suite.sh`, the checks init selects, and the rest of `configure()`: the Go module setup, the bundled Cucumber runner, exactly one matching `--require` argument, and the added `self-go-race` and `self-spec`.

Only a live run can prove that `sh test/live/real-use.sh kogen` passes end to end. This change does not claim it.

## Decisions
- configure in test/live/projects/kogen.sh requires exactly the Go checks go-format, go-vet and go-test, and keeps every other guard and addition it has (decision: D1, round 1) (constraint: Each of the three that is missing or does not run in cli/ still fails naming the check) (evidence: test/live/projects/kogen.sh; cli/go.mod) (assumption: the returned checks were read in the source of the pinned kogen-coordinator module, which is not tracked in this repository) (source: request)
- A Go test in its own file under cli/ runs that configure on a temporary configuration made from project.Detect for a tracked cli/go.mod, with the setup command and the bundled acceptance runner (decision: D2, round 1) (constraint: The check names and commands come from project.Detect, never from a list typed into the test) (constraint: The test finds the script from its package directory as cli/release_test.go does, and runs in the go layer without a model, a build tag or a skip) (evidence: cli/release_test.go; test/suite.sh; cli/go.mod) (source: request)
- The Go bullet of SET-10 lists go-format, go-vet and go-test in the order detection returns them, with go test -vet=off ./... for go-test and no go-build (decision: D3, round 1) (evidence: spec/prose/01-project-setup.md) (source: request)
- The earlier Intent fix-self-fixture-steps-dir loses only its go-build example row and the go-build entry of its handwritten configuration (decision: D4, round 1) (constraint: Every other assertion of that Intent stays as strict as it is) (evidence: .kogen/intents/fix-self-fixture-steps-dir/acceptance.feature; features/steps/fix-self-fixture-steps-dir__fixture/config.cjs) (source: request)

## Source comparison
- Addressed: Need 1, acceptance item 1 and the unchanged guards: D1 and the scenario "The self project configures on exactly the detected checks".
- Addressed: Need 2 and acceptance item 2: D2 and the scenario "A Go test keeps the script and detection together".
- Addressed: Need 3 and acceptance item 3: D3 and the scenario "SET-10 describes the Go checks detection returns".
- Superseded: the `go-build` refusal of `fix-self-fixture-steps-dir`: D4.
- Omitted: the earlier Intent `usable-check-protection` lists `go-build` in a scripted fixture of its own that does not use `kogen.sh`, so it stays.
- Omitted: the end-to-end live run, which the request names as provable only live.

## Tests
- configure() accepts exactly the Go checks detection returns: the new Go test under cli/ that runs it on project.Detect's checks (regression)
- configure() refuses a missing Go check, setup, runner or matching --require argument: the first acceptance scenario and the fix-self-fixture-steps-dir outlines (scenario)
- SET-10 states the detected Go checks: the third acceptance scenario checks the changed text (scenario)

## Proof size
The small Go driver exists because `project.Detect` is a Go function with no command that prints its result; no existing step or fixture shows what it returns without a model call. The steps find the new Go test by its use of `project.Detect(` and `kogen.sh`, not by a name, and run it in a disposable copy where the script or detection is changed.

## Feasibility
- none
