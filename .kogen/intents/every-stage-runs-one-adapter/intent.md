# Run every stage on the kogen-executor adapter

Slug: every-stage-runs-one-adapter
Model: not applicable — the program imports another package for the same calls; no state or transition is added
Acceptance:
- .kogen/intents/every-stage-runs-one-adapter/acceptance.feature
- features/steps/every-stage-runs-one-adapter__steps.js
- features/steps/every-stage-runs-one-adapter__driver/observe_test.go

Kogen's program holds two adapters for the same external agent tool: `executor/claudecode` of kogen-executor and its own copy in `cli/internal/claudecode`. Shape, Build and Review run the copy, so fixes made in kogen-executor reach the release and change nothing for them. After this change the whole program uses the adapter of kogen-executor. The copy and its tests stay in the tree, unused by the program; later requests remove them.

This changes for the three stages, on purpose, to what kogen-executor already does: rounds start with the permission mode `bypassPermissions` while the hook still refuses writes to protected files, transient provider failures are run again, silent rounds end, and events carry the added fields, `elapsed_ms` and `result_images` among them. The count of images and the prompt texts about opening pictures with Read arrive with the import: add no code for them and leave the wording of the testing rules.

Unchanged: the native roles, the other external tool, all commands and their output, the files under `.kogen/claude-code` in the home, the fields `claude_code_version` and `claude_code_source` of a result, exit codes, and the refusal of unknown executors.

The scripted agent program inside `features/steps/claude-code-daily-update-after-hook-self-test__steps.js` belongs to the earlier Intent `claude-code-daily-update-after-hook-self-test`. Apply its approved replacement: only the two fixed permission modes in it change, and the scenarios of that Intent stay as they are.

In Go tests of `cli` the adapter's hook command is the test binary itself. A scripted round with a Bash or write call would start the whole test suite again as a hook, so a test that needs a completed tool call scripts a `read`.

Only a live run can prove that the real agent program accepts these arguments in all three roles. This change does not claim it.

## Decisions
- Everything in cli outside cli/internal/claudecode uses the package github.com/KogenAI/kogen-executor/executor/claudecode, namely externalExecutor, the hook subcommand and uninstall, provider list, update and login, and the receipts (decision: D1, round 1) (constraint: cli/go.mod and cli/go.sum do not change) (constraint: The copy in cli/internal/claudecode stays in the tree with its tests, and nothing the program is built from imports it) (evidence: cli/engine.go; cli/main.go; cli/native.go; cli/receipt.go; cli/go.mod) (assumption: that the adopted kogen-executor version has DailyUpdate, Update, Active, FirstField, SourcePinned and the declaration of images was read in the source of the pinned module, which is not tracked in this repository) (source: request)
- When the executor_started event of a Build has no claude_code_source, the receipts use SourcePinned, so a result says pinned or updated as before (decision: D2, round 1) (constraint: A source the event names is kept) (evidence: cli/receipt.go; cli/receipt_test.go) (source: request)
- externalExecutor sets DailyUpdate, so Shape, Build and Review keep the daily check, and kogen init still makes no check (decision: D3, round 1) (constraint: No setting is added) (evidence: cli/engine.go) (source: request)
- The scripted agent program fake-claude.js reports the permission mode it was started with in every init event and hook input it writes, instead of a fixed acceptEdits, and so does the scripted program in the step file of claude-code-daily-update-after-hook-self-test (decision: D4, round 1) (constraint: Every scenario and assertion of that earlier Intent stays unchanged and true) (evidence: test/acceptance/fixtures/claude/fake-claude.js; features/steps/claude-code-daily-update-after-hook-self-test__steps.js) (source: request)
- The specification names github.com/KogenAI/kogen-executor/executor/claudecode as the place of the adapter, and says that in all three roles the tool's own Read shows image files to the model and that these are not Kogen-custodied typed images (decision: D5, round 1) (constraint: In spec/reference/executor-contract.md this is the table at the top, the paragraph that starts with Claude Code and the row images of the capability table) (constraint: In spec/reference/configuration-details.md the Delivery status paragraph no longer says that typed images are not provided without that addition) (evidence: spec/reference/executor-contract.md; spec/reference/configuration-details.md) (source: request)

## Source comparison
- Addressed: Need 1 and acceptance items 1 and 2: D1 and the scenarios "The program holds one adapter and its models can receive images" and "The program is built without the copy".
- Addressed: acceptance item 3, with `--permission-mode` followed by `bypassPermissions`: D1 and the outline "A <role> round succeeds with the permission mode of kogen-executor".
- Addressed: acceptance item 4, with `elapsed_ms`: D1 and the scenario "A completed tool call of a Build round has its elapsed time".
- Addressed: acceptance item 5, for externalExecutor and receipts.external: D1 and the scenario "The program holds one adapter and its models can receive images".
- Addressed: Need 2 and acceptance item 6, with `pinned` and `updated`: D2 and the scenario "A result says pinned when the start event names no source".
- Addressed: Need 3 and the daily check that stays covered: D3 and the outline "A <role> start keeps the daily check".
- Addressed: Need 5: D4, the scenario "The scripted agent program reports the permission mode it was started with" and the replaced step file.
- Addressed: Need 6 and acceptance item 7: D5 and the scenario "The specification says where the adapter lives and how its models see images".
- Omitted: Need 4 and Need 7 ask for no change; the prose above states both.
- Superseded: the permission mode `acceptEdits` of the three stages. The copy keeps it, and so do the copy's own tests.

## Tests
- externalExecutor returns the adapter of kogen-executor, and both routes report images in every role: cases added to cli/executor_wiring_test.go (integration)
- Each role starts its rounds with bypassPermissions, and a completed tool call of a Build has elapsed_ms: cases added to cli/claude_limits_test.go (integration)
- A role start makes one check when the last is 25 hours old and none when it is 23 hours old: a case added to cli/claude_limits_test.go (integration)
- A start event without a source stamps pinned: a case added to cli/receipt_test.go (unit)
- The program is built without the copy: the scenario "The program is built without the copy" (scenario)
- Targets and the reported turn limit stay as they are: TestClaudeAdvisoryTargets and TestClaudeReportedTurnLimit in cli/claude_limits_test.go (existing)
- The hook subcommand refuses protected writes and uninstall removes the runtime: cli/executor_hook_test.go and cli/claude_runtime_test.go (existing)
- none: no collection scenario, because the change handles one role start and one round at a time and lists, imports or syncs no records

## Proof size
The small Go driver exists because the routes are internal to the program's main package, and no existing step shows their type, their capabilities or the events of a single round. It is laid over the package only while a step runs and asserts nothing about the product; the expected values are in the feature.

## Feasibility
- none
