# Add generate command to main kogen program

Slug: generate-command-in-main-program
Model: not applicable — plain CLI command wiring delegating to kogen-setup/generate with no stateful transitions
Acceptance:
- .kogen/intents/generate-command-in-main-program/acceptance.feature
- features/steps/generate-command-in-main-program__steps.js

Add a top-level `generate` command to `kogen` beside `init` in `cli/main.go` and dispatch it in `cli/engine.go` to `GenerateWith(s *sys.Session, stack, app, dir, menu string, opts Options) (exit int, path string, err error)` with `Options{StartingPoint int, ExtraFlags []string}` from the already-pinned `github.com/KogenAI/kogen-setup/generate` package, which creates `dir/app` from the selected starting point of `<menu><stack>.json`. The command takes `generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]` with `--menu` defaulting to `https://stack.menu/generators/` and `--starting-point` defaulting to `1`. Generator output goes to standard error and standard output receives exactly one JSON object `{"exit": <int>, "path": <string or null>, "error": <string or null>}`. Wrong arguments exit 2 and print that JSON object with the usage line as `error`. The command requires no provider login and no existing project. List `generate` beside `init` in top-level help and register its help entry in `cli/help.go`, keeping the synced help-page copies consistent.

## Decisions
- Add top-level generate to cli/main.go beside init and dispatch it in cli/engine.go to generate.GenerateWith from the already-pinned github.com/KogenAI/kogen-setup/generate package without requiring a provider login or an existing project (decision: D1, round 1) (constraint: cli/go.mod and cli/go.sum remain unchanged) (constraint: generate requires no provider login and no existing repository or .kogen configuration) (evidence: cli/main.go; cli/engine.go; cli/go.mod) (source: request)
- Accept generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...] with --menu defaulting to https://stack.menu/generators/ and --starting-point defaulting to 1, sending generator output to stderr and printing exactly one JSON object {"exit": <int>, "path": <string or null>, "error": <string or null>} on stdout, with wrong arguments exiting 2 and setting error to the usage line (decision: D2, round 1) (constraint: Arguments after -- are passed literally as Options.ExtraFlags) (constraint: Wrong arguments exit 2 and write only the JSON result object to stdout) (evidence: cli/main.go; cli/engine.go; cli/third_party/kogen-loop/sys/sys.go) (source: request)
- List generate beside init in the top help page and add its command help entry in cli/help.go, keeping the synced help page copies updated so existing help-page tests pass (decision: D3, round 1) (constraint: cli/main.go topPage, spec/prose/09-cli-and-process.md, spec/features/09-cli-and-process.feature, cli/parse_test.go and test/acceptance/support/handlers.js stay byte-identical for the top help page) (evidence: cli/main.go; cli/help.go; cli/help_test.go; cli/help_pages_spec_test.go; cli/parse_test.go; spec/prose/09-cli-and-process.md; spec/features/09-cli-and-process.feature; test/acceptance/support/handlers.js) (source: request)

## Source comparison
- Top-level `generate` command beside `init` in `cli/main.go` and dispatch in `cli/engine.go` calling `GenerateWith(s *sys.Session, stack, app, dir, menu string, opts Options) (exit int, path string, err error)` with `Options{StartingPoint int, ExtraFlags []string}` against `<menu><stack>.json`: addressed in prose, D1, and acceptance scenarios 1 and 2.
- Command line `generate [--menu <prefix>] [--starting-point <n>] <stack> <app> <dir> [-- <generator-flag>...]` with defaults `https://stack.menu/generators/` and `1`, exercised by `kogen generate --menu <fixture prefix> <stack> my_app <empty directory>` and `--starting-point 2` with two flags after `--`: addressed in prose, D2, and acceptance scenarios 1, 2, and 3.
- Generator output on stderr and one JSON object `{"exit": <int>, "path": <string or null>, "error": <string or null>}` on stdout: addressed in prose, D2, and acceptance scenarios 1, 2, and 3.
- Wrong arguments exit 2 with the usage line as JSON `error` and write nothing to the target: addressed in prose, D2, and acceptance scenario 3.
- No provider login and no existing project required: addressed in prose, D1, and acceptance scenarios 1 and 2 (isolated empty HOME and empty working directory).
- Help listing `generate` beside `init` and registering it in `cli/help.go` (plus synced top help copies): addressed in prose, D3, and acceptance scenario 4.

## Tests
- Generate creates dir/app from a fixture menu with no login or existing project and prints the JSON result on stdout while sending generator output to stderr: scenario "Generate creates the application" in acceptance.feature (scenario)
- Starting point selection and extra generator flags after -- reach the generator command literally: scenario "The caller's choices reach the generator" in acceptance.feature (scenario)
- Wrong arguments exit 2 with the usage line in the JSON error field and write nothing to the target: scenario "Wrong arguments are refused with the usage" in acceptance.feature (scenario)
- Top-level help lists generate beside init and stays in sync across CLI, spec and acceptance handlers: scenario "Help lists the command" in acceptance.feature and existing TestParseHelpPagesCLI3, TestPrintedHelpPagesMatchChapter09AndHandlers and TestHelpDispatchDoesNotLocateRuntime (scenario)

## Feasibility
- none
