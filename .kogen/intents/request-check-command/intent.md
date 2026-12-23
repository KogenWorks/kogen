# Add kogen intent check-request

Slug: request-check-command
Model: not applicable — one read-only command that prints a result and keeps no state between calls
Acceptance:
- .kogen/intents/request-check-command/acceptance.feature
- features/steps/request-check-command__steps.js

Kogen has no command that checks a request before it is shaped. `kogen intent shape` drafts a whole Intent before it can end with `intent/not_ready: the request contradicts itself`, `kogen intent recheck` needs a retained draft, and `kogen intent preflight` looks only at prerequisites. A person, or a queue that submits requests, therefore learns only after minutes that two lines of a request cannot both hold.

This change adds `kogen intent check-request <file|-> [--json] [--project DIR]`. The check itself exists: `shape.CheckRequestText` in kogen-shaping, delivered by that repository's Intent `request-contradictions-checked-alone`. The version pinned in `cli/go.mod` has it, so the protected files `cli/go.mod` and `cli/go.sum` stay as they are. The function takes the project folder, the request text, the provider client and the external executor, and returns `Findings`, the lines of the model-free request check, and `Contradictions`, each with `First`, `Second`, `FirstLine`, `SecondLine` and `Why`. It asks no model when there are `Findings`.

The command is wiring: grammar and input in `cli/main.go`, dispatch in `cli/engine.go`, printing of the result, the help page in `cli/help.go`, the Zsh completion in `cli/facts.go`, and the documents named in D8.

The exact list of `kogen intent` rows in the acceptance of the earlier Intent `fix-installed-intent-help-export-expectation` is replaced in this package, because that list now also holds `check-request`. Its other assertions stay as strict as they are.

## Decisions
- `kogen intent check-request <file|-> [--json] [--project DIR]` reads the request from the file, or from standard input for `-`, runs `shape.CheckRequestText` of the pinned kogen-shaping and takes no Intent name (decision: D1, round 1) (constraint: The file, the project directory and the loopback test addresses are validated with the errors `kogen intent shape` gives for them) (constraint: cli/go.mod and cli/go.sum are not changed) (evidence: cli/go.mod; cli/main.go; cli/engine.go) (source: request)
- With no finding it prints `No contradiction found in the request.` and exits 0 (decision: D2, round 1) (evidence: cli/engine.go; spec/prose/09-cli-and-process.md) (source: request)
- With contradictions it prints, for each, both request lines with their line numbers and the reason, and exits 5, the code for refusal or action required (decision: D3, round 1) (constraint: Each request line stands on an output line of its own together with its number) (evidence: cli/help.go) (assumption: the request leaves the words around the lines open, so the user must confirm that their wording is free) (source: request)
- The lines of a finding of the model-free request check are printed as `kogen intent shape` prints them, also with exit 5 (decision: D4, round 1) (evidence: cli/native.go) (source: request)
- When the check could not be made, the error is reported like any other error of Kogen, with that error's exit code, and this is never reported as "no contradiction" (decision: D5, round 1) (constraint: With `--json` such an error is the same error line and no findings object is printed) (evidence: cli/native.go; cli/engine.go) (assumption: the user must confirm that an error under `--json` stays a plain error line) (source: request)
- `--json` prints one JSON object with a list `findings`, and the exit codes are the same as without `--json` (decision: D6, round 1) (constraint: A contradiction has `kind` `contradiction`, `lines` with the two line numbers, `quotes` with the two lines, and `why`) (constraint: A finding of the model-free check has `kind` `request` and `text`) (constraint: With no finding the list is empty) (evidence: cli/main.go; cli/native.go) (source: request)
- The command changes no tracked file, creates no Intent and starts no shaping (decision: D7, round 1) (constraint: It writes no stage result and prepares no dispatcher knowledge, because both belong to a named Intent) (evidence: cli/result.go; cli/knowledge.go) (source: request)
- `check-request` is listed where the other `kogen intent` commands are: the help pages, the listing of `kogen intent`, the Zsh completion, `spec/prose/09-cli-and-process.md` and the `intentHelp` text in `test/acceptance/support/handlers.js` (decision: D8, round 1) (constraint: The row of the listing is the same in the program, in chapter 09 and in `intentHelp`) (constraint: The row stands outside the usage, export and inspect rows, which an earlier Intent keeps adjacent) (evidence: cli/help_pages_spec_test.go; cli/facts.go; spec/prose/09-cli-and-process.md; features/steps/fix-installed-intent-help-export-expectation__steps.js) (source: request)
- Every existing command, its output and its exit codes stay unchanged, except that the help pages, the listing and the completion now also name `check-request`, and `kogen intent shape` does not call the new command (decision: D9, round 1) (evidence: cli/main.go; cli/engine.go; cli/parse_test.go) (source: request)
- The exact row list in the acceptance of `fix-installed-intent-help-export-expectation` becomes the listing as it is after this change (decision: D10, round 1) (constraint: Only the rows of that one list change) (evidence: .kogen/intents/fix-installed-intent-help-export-expectation/acceptance.feature; cli/main.go) (assumption: the list already lacked the removal of `refine` and the new text of `shape`, and the user must confirm that both are corrected with the new row) (source: request)

## Source comparison
- Need 1, input and no Intent name: D1; scenarios 1 and 2 use the file with `--project` and standard input inside the project.
- Need 2, no finding: D2 and scenario 3.
- Need 3, contradictions and model-free findings: D3, D4 and scenarios 1 and 5. Scenario 5 compares with what `kogen intent shape` prints for the same request.
- Need 4, a check that could not be made: D5 and scenario 4, with and without `--json`.
- Need 5, `--json`: D6 and scenarios 2, 3 and 5.
- Need 6, nothing changed: D7; the scenarios that check a request compare `git status`, HEAD and `.kogen/intents` before and after.
- Need 7, listed everywhere: D8 and scenario 6, which starts with `kogen intent check-request --help`.
- Unchanged commands: D9 and the existing tests.
- Omitted: the timing figures of the request are background and set no requirement.

## Tests
- A contradiction is printed with lines, numbers and reason and exits 5: scenario 1 in acceptance.feature (scenario)
- The JSON object for contradictions, for no finding and for a model-free finding: scenarios 2, 3 and 5 in acceptance.feature (scenario)
- No finding prints the fixed line and exits 0: scenario 3 in acceptance.feature (scenario)
- A check that could not be made is an error and never "no contradiction": scenario 4 in acceptance.feature (scenario)
- A model-free finding is printed as Shape prints it, with exit 5: scenario 5 in acceptance.feature (scenario)
- The project keeps its Git status and Intents: the last step of scenarios 1 and 4 and a step of scenarios 2 and 3 in acceptance.feature (scenario)
- The grammar of the command and the exact listing of `kogen intent`: update the intent page and add cases for the new command in cli/parse_test.go (unit)
- Zsh offers the command, its options and files for its argument: add cases to TestZshDynamicWiring in cli/completion_test.go (integration)
- The listing is the same in the program, chapter 09 and `intentHelp`: TestPrintedHelpPagesMatchChapter09AndHandlers in cli/help_pages_spec_test.go (existing)
- The parts of `shape.CheckRequestText` that the CLI uses are pinned: add a test and its inventory rows to cli/consumes/kogen-shaping (integration)

## Feasibility
- evidence: {"id":"line-number-observer","kind":"observer","inputs":[],"observers":["features/steps/request-check-command__steps.js"],"checks":[{"name":"good","command":"node features/steps/request-check-command__steps.js good","exit":0,"output":"accepted both lines with their numbers\n"},{"name":"bad","command":"node features/steps/request-check-command__steps.js bad","exit":1,"output":"rejected wrong line numbers\n"}]}
