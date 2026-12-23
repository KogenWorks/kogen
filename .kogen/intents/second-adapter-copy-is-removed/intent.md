# Delete the unused adapter copy

Slug: second-adapter-copy-is-removed
Model: not applicable — files are deleted and a test over source text is added; nothing has state.
Acceptance:
- .kogen/intents/second-adapter-copy-is-removed/acceptance.feature
- features/steps/second-adapter-copy-is-removed__steps.js

`cli/internal/claudecode` is a second copy of the adapter in kogen-executor, `executor/claudecode`. No command uses it since `every-stage-runs-one-adapter`, and no earlier Intent tests it since `copied-adapter-checks-are-retired`. It still compiles and is the first hit of every search, so a fix can land there and change nothing in the program.

- Delete the folder `cli/internal/claudecode` whole: 15 program files and 11 test files. Nothing in cli replaces it.
- Add Go tests in cli: the lasting test that the folder is gone, and a check that fails when a package of the kogen module outside `cli/third_party` declares a type with the methods `Describe` and `Start` of the `Executor` interface of kogen-executor.

Unchanged: every command, its output and exit codes; `cli/go.mod` and `cli/go.sum`; the acceptance of all earlier Intents; all scenarios in `spec/features`. `cli/retired_adapter_checks_test.go` names the import path of the copy as an unwanted import and stays as it is.

## Decisions
- The folder cli/internal/claudecode is deleted with its tests, and nothing in cli replaces it (decision: D1, round 1) (constraint: cli/go.mod and cli/go.sum do not change) (evidence: cli/internal/claudecode/claudecode.go; cli/go.mod; cli/receipt.go) (source: request)
- A Go test in cli fails when any package of the kogen module outside cli/third_party declares a type with the methods Describe and Start, and the failure names the file (decision: D2, round 1) (constraint: The methods of a type count together when they are in different files of its package) (constraint: A type that embeds an Executor and declares only Start is allowed) (constraint: Test files are not checked) (evidence: cli/receipt.go) (source: request)
- The check compares method names and not their signatures (decision: D3, round 1) (assumption: that an unrelated type with methods named Describe and Start may also be reported) (source: request)
- The absence of the folder is a kept scenario and a lasting Go test, not a one-time proof, because the request asks for it as a Go test in cli (decision: D5, round 1) (evidence: cli/retired_adapter_checks_test.go; test/suite.sh) (source: request)
- How the check reads the source, and the names and files of its tests, are left to Build (decision: D6, round 1) (constraint: The acceptance steps run every Go test of cli that is not in go-tests-before.txt of this Intent, the list of the tests cli had when this was shaped) (evidence: cli/retired_adapter_checks_test.go; test/suite.sh) (revises: D4 because the request names no way to read the source, so the steps must accept any correct check) (source: request)

## Source comparison
- Addressed: Need 1 and acceptance item 1: D1, D5 and the scenario "The adapter copy is gone".
- Addressed: Need 2 and acceptance item 2: D2 and the scenario "The check passes on the tree".
- Addressed: acceptance item 3: D2 and the outlines "The check fails for <addition>" and "The check passes for <addition>".
- Omitted: the list of unchanged things asks for no change; the prose above states it.
- Superseded: the tests inside the deleted folder. They test only the copy.

## Tests
- The folder cli/internal/claudecode does not exist and go list names no package whose path ends in internal/claudecode: a new Go test in cli (integration)
- No package of the kogen module outside cli/third_party declares a type with both methods: a new Go test in cli that runs the check on the tree (integration)
- The check reports a type with both methods and names the file, also for methods in two files, and reports nothing for a type with only Start, a test file or third_party: a new table test in cli over made-up packages in a temporary folder (unit)
- none: no collection scenario, because the check reads source files once and works with no data store or external service

## Proof size
More than half of the package is go-tests-before.txt, a plain list of 339 test names with one name on each line. It lets the steps find the added tests without fixing their names, their files or how they read the source. The rest is one feature and one step file; there is no separate driver program.

## Feasibility
- none
