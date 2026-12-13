# Refuse empty project paths on CLI reads

Slug: cli-refuse-empty-project-on-reads
Model: not applicable — the change is a stateless argument-validation rule in two command-line parsers
Acceptance:
- .kogen/intents/cli-refuse-empty-project-on-reads/acceptance.feature
- features/steps/cli-refuse-empty-project-on-reads__steps.js

When a script passes an explicitly empty checkout path to `--project`, the read commands `kogen context`, `kogen intent list`, `kogen intent inspect <run id>`, `kogen intent preflight <slug>` and `kogen intent usage` silently select the current directory today, because the empty string reaches `discover` in `cli/facts.go`, which defaults it to ".". After the change each of these commands, given an explicitly empty `--project` value in either spelling (`--project=` or `--project ''`), exits 2 before selecting a checkout and answers with the existing JSON error format: error reason `invalid_argument`, a detail that names `--project`, and no checkout and no project data. The refusal is made where the flag is read, in the read-command parser in `cli/facts.go` (the `--project` case) and in the usage parser in `cli/usage.go` (the `project` case), where an absent flag and an explicitly empty one are still distinguishable.

Omitting `--project` still selects the current directory. A nonempty value in either spelling selects the supplied directory, including when the caller is inside a different project. A missing nonempty directory still returns `project_unavailable` and exits 3. The change is confined to these CLI reads: no provider calls and no change to how the phases process work. The edits are limited to `cli/facts.go`, `cli/usage.go` and a Go regression test.

## Decisions
- An explicitly empty `--project` value is refused by the read-command parser and the usage parser with the existing `invalid_argument` JSON error, exit 2, before any checkout is selected; the answer carries a null checkout and null data. (decision: D1, round 1) (evidence: cli/facts.go; cli/usage.go) (source: request)
- The refusal applies to both spellings, `--project=` and `--project ''`, because both hand the parser an empty string. (decision: D2, round 1) (evidence: cli/facts.go; cli/usage.go) (source: request)
- The error detail follows the existing `kogen <command path>: ...` shape and the wording of the existing empty-value refusals, `--project must not be empty`; the acceptance requires only that it names `--project`. (decision: D3, round 1) (evidence: cli/facts.go; cli/main.go) (source: request)
- Omitting `--project` keeps using the current directory; a nonempty value in either spelling selects the supplied directory even from inside a different project; a missing nonempty directory keeps `project_unavailable` with exit 3. (decision: D4, round 1) (evidence: cli/facts.go; cli/usage.go) (source: request)
- The internal shell-completion helper that shares the read-command parser (`__complete`) is not among the commands requested and keeps its current behavior. (decision: D5, round 1) (evidence: cli/facts.go) (assumption: the user confirms the hidden completion helper is outside the requested commands) (source: request)
- No setting, flag, comment, fallback or compatibility path is added; the change is two refusals at the point where the flag value is read. (decision: D6, round 1) (evidence: cli/facts.go; cli/usage.go) (source: request)
- The new Cucumber step registrations and hooks, including the fixtures and the build of the CLI, disable the inherited timeout for each registration and run their child processes with no deadline, following the no-hard-limits decisions of the request. (decision: D7, round 1) (evidence: features/steps/read-command-project-answers-name-the-folder__steps.js) (source: request)

## Source comparison
- Request wanted 1 (empty `--project` in either spelling exits 2 with `invalid_argument` naming `--project`, no checkout or data, for context, intent list, inspect with a valid run ID, preflight with a valid slug and usage): addressed by the first scenario, whose ten rows cover both spellings of all five commands.
- Request wanted 2 (omitted flag uses the current directory; both nonempty forms select the supplied directory from inside another project; missing nonempty directory gives `project_unavailable`, exit 3): addressed by the second, third and fourth scenarios.
- Request wanted 3 (confined to CLI reads, no provider calls, phases unchanged): addressed by limiting the edits to `cli/facts.go`, `cli/usage.go` and a test.
- The earlier fix of the `cli/main.go` parser (`reject-empty-cli-option-values`) is unchanged and stays covered by its own checks.
- Request statement about new Cucumber steps having no inherited timeouts and no child-process deadlines: addressed by Decision D7 and the step file.

## Tests
- Empty `--project` in both spellings is refused with exit 2 and `invalid_argument` by all five read commands: add `cli/empty_project_read_test.go` reproducing the failure on the unfixed parsers (regression)
- The same refusal, plus omitted, nonempty and missing-directory project selection, through the real CLI binary from inside a different project: `.kogen/intents/cli-refuse-empty-project-on-reads/acceptance.feature` (scenario)
- Existing parser and context checks keep passing unchanged: `cli/facts_test.go`, `cli/usage_test.go`, `cli/parse_test.go` (existing)

## Feasibility
- none
