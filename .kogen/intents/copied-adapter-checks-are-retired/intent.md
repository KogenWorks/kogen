# Retire acceptance of the unused adapter copy

Slug: copied-adapter-checks-are-retired
Model: not applicable — files are deleted, one import changes and Go tests are added; no state or transition changes
Acceptance:
- .kogen/intents/copied-adapter-checks-are-retired/acceptance.feature
- features/steps/copied-adapter-checks-are-retired__steps.js

`cli/internal/claudecode` is a second copy of the adapter in kogen-executor, `executor/claudecode`. No command uses it since `every-stage-runs-one-adapter`, but earlier Intents still test it by its path, so it cannot be deleted. This change removes those ties. The next request deletes the copy.

- The Intent `active-runtime-must-be-executable` stays. Apply the approved replacement of its driver, `features/steps/active-runtime-must-be-executable__driver/main.go`: only the import changes, to the adapter of kogen-executor. Its scenarios and its other files do not change.
- 23 earlier Intents are retired whole, file by file as listed below. Delete also the folders that become empty. Add no replacement for their scenarios beyond what this Intent names.
  - Masking, sign-in token, runtime and update, session files and hook: 18 Intents test only the unused copy. kogen-executor has the behaviour and its own tests.
  - `simplify-kogen` and `claude-runtime-use-snapshot-tests`: their rules end with the copy.
  - `kogen-publish-claude-code-receipts-atomically`: its driver calls `stampClaudeCode`, which cli no longer has. Its rule stays in `cli/receipt.go`, and `cli/receipt_test.go` gets the failed write it lacks.
  - `k-consumes-executor-runtime-checks`: it patches a text that the adopted kogen-executor no longer has, to simulate checks that version contains. `TestClaudeChecks` in `cli/readiness` stays.
  - `shipped-adapter-ignores-startup-events`: it landed after 3dc1cef and tests the copy.
- Go tests in cli, without network, keep the result: see Tests.

Unchanged: the folder `cli/internal/claudecode` and its Go tests; `cli/receipt.go`; every command, its output and exit codes; `cli/go.mod` and `cli/go.sum`; the earlier Intent `claude-code-daily-update-after-hook-self-test`; all scenarios in `spec/features`.

This change retires .kogen/intents/kogen-claudecode-redact-attached-headers/acceptance.feature.
This change retires .kogen/intents/kogen-claudecode-redact-attached-headers/controls.json.
This change retires .kogen/intents/kogen-claudecode-redact-attached-headers/intent.md.
This change retires features/steps/kogen-claudecode-redact-attached-headers__driver/observe_test.go.
This change retires features/steps/kogen-claudecode-redact-attached-headers__steps.js.
This change retires .kogen/intents/kogen-claudecode-redact-dotted-assignments/acceptance.feature.
This change retires .kogen/intents/kogen-claudecode-redact-dotted-assignments/controls.json.
This change retires .kogen/intents/kogen-claudecode-redact-dotted-assignments/intent.md.
This change retires features/steps/kogen-claudecode-redact-dotted-assignments__driver/observe_test.go.
This change retires features/steps/kogen-claudecode-redact-dotted-assignments__steps.js.
This change retires .kogen/intents/kogen-claudecode-redact-empty-secret/acceptance.feature.
This change retires .kogen/intents/kogen-claudecode-redact-empty-secret/controls.json.
This change retires .kogen/intents/kogen-claudecode-redact-empty-secret/intent.md.
This change retires features/steps/kogen-claudecode-redact-empty-secret__driver/observe_test.go.
This change retires features/steps/kogen-claudecode-redact-empty-secret__steps.js.
This change retires .kogen/intents/kogen-redact-dotted-secret-names/acceptance.feature.
This change retires .kogen/intents/kogen-redact-dotted-secret-names/controls.json.
This change retires .kogen/intents/kogen-redact-dotted-secret-names/intent.md.
This change retires features/steps/kogen-redact-dotted-secret-names__driver/observe_test.go.
This change retires features/steps/kogen-redact-dotted-secret-names__steps.js.
This change retires .kogen/intents/kogen-redact-user-and-proxy-flags/acceptance.feature.
This change retires .kogen/intents/kogen-redact-user-and-proxy-flags/controls.json.
This change retires .kogen/intents/kogen-redact-user-and-proxy-flags/intent.md.
This change retires features/steps/kogen-redact-user-and-proxy-flags__driver/observe_test.go.
This change retires features/steps/kogen-redact-user-and-proxy-flags__steps.js.
This change retires .kogen/intents/claude-setup-token-output-contract/acceptance.feature.
This change retires .kogen/intents/claude-setup-token-output-contract/controls.json.
This change retires .kogen/intents/claude-setup-token-output-contract/intent.md.
This change retires features/steps/claude-setup-token-output-contract__steps.js.
This change retires .kogen/intents/claude-setup-token-parser-tests/acceptance.feature.
This change retires .kogen/intents/claude-setup-token-parser-tests/controls.json.
This change retires .kogen/intents/claude-setup-token-parser-tests/intent.md.
This change retires features/steps/claude-setup-token-parser-tests__steps.js.
This change retires .kogen/intents/kogen-setup-token-ansi-escapes/acceptance.feature.
This change retires .kogen/intents/kogen-setup-token-ansi-escapes/controls.json.
This change retires .kogen/intents/kogen-setup-token-ansi-escapes/intent.md.
This change retires features/steps/kogen-setup-token-ansi-escapes__driver/observe_test.go.
This change retires features/steps/kogen-setup-token-ansi-escapes__steps.js.
This change retires .kogen/intents/kogen-setup-token-two-byte-esc-v2/acceptance.feature.
This change retires .kogen/intents/kogen-setup-token-two-byte-esc-v2/controls.json.
This change retires .kogen/intents/kogen-setup-token-two-byte-esc-v2/intent.md.
This change retires features/steps/kogen-setup-token-two-byte-esc-v2__driver/observe_test.go.
This change retires features/steps/kogen-setup-token-two-byte-esc-v2__steps.js.
This change retires .kogen/intents/claude-runtime-unsupported-platform-test/acceptance.feature.
This change retires .kogen/intents/claude-runtime-unsupported-platform-test/controls.json.
This change retires .kogen/intents/claude-runtime-unsupported-platform-test/intent.md.
This change retires features/steps/claude-runtime-unsupported-platform-test__steps.js.
This change retires .kogen/intents/claude-version-helper-contract-tests/acceptance.feature.
This change retires .kogen/intents/claude-version-helper-contract-tests/controls.json.
This change retires .kogen/intents/claude-version-helper-contract-tests/intent.md.
This change retires features/steps/claude-version-helper-contract-tests__steps.js.
This change retires .kogen/intents/future-harness-check-is-due/acceptance.feature.
This change retires .kogen/intents/future-harness-check-is-due/controls.json.
This change retires .kogen/intents/future-harness-check-is-due/intent.md.
This change retires features/steps/future-harness-check-is-due__steps.js.
This change retires .kogen/intents/kogen-claudecode-update-utf8-truncate/acceptance.feature.
This change retires .kogen/intents/kogen-claudecode-update-utf8-truncate/controls.json.
This change retires .kogen/intents/kogen-claudecode-update-utf8-truncate/intent.md.
This change retires features/steps/kogen-claudecode-update-utf8-truncate__driver/observe_test.go.
This change retires features/steps/kogen-claudecode-update-utf8-truncate__steps.js.
This change retires .kogen/intents/malformed-harness-read-tests/acceptance.feature.
This change retires .kogen/intents/malformed-harness-read-tests/controls.json.
This change retires .kogen/intents/malformed-harness-read-tests/intent.md.
This change retires features/steps/malformed-harness-read-tests__steps.js.
This change retires .kogen/intents/bounded-stderr-persistence-tests/acceptance.feature.
This change retires .kogen/intents/bounded-stderr-persistence-tests/controls.json.
This change retires .kogen/intents/bounded-stderr-persistence-tests/intent.md.
This change retires features/steps/bounded-stderr-persistence-tests__steps.js.
This change retires .kogen/intents/claudecode-transcript-pruning-tests/acceptance.feature.
This change retires .kogen/intents/claudecode-transcript-pruning-tests/controls.json.
This change retires .kogen/intents/claudecode-transcript-pruning-tests/intent.md.
This change retires features/steps/claudecode-transcript-pruning-tests__steps.js.
This change retires .kogen/intents/first-prompt-size-contract/acceptance.feature.
This change retires .kogen/intents/first-prompt-size-contract/controls.json.
This change retires .kogen/intents/first-prompt-size-contract/intent.md.
This change retires features/steps/first-prompt-size-contract__steps.js.
This change retires .kogen/intents/kogen-hook-dangling-link-real-parent/acceptance.feature.
This change retires .kogen/intents/kogen-hook-dangling-link-real-parent/controls.json.
This change retires .kogen/intents/kogen-hook-dangling-link-real-parent/intent.md.
This change retires features/steps/kogen-hook-dangling-link-real-parent__driver/observe_test.go.
This change retires features/steps/kogen-hook-dangling-link-real-parent__steps.js.
This change retires .kogen/intents/simplify-kogen/acceptance.feature.
This change retires .kogen/intents/simplify-kogen/controls.json.
This change retires .kogen/intents/simplify-kogen/intent.md.
This change retires features/steps/simplify-kogen__steps.js.
This change retires .kogen/intents/claude-runtime-use-snapshot-tests/acceptance.feature.
This change retires .kogen/intents/claude-runtime-use-snapshot-tests/controls.json.
This change retires .kogen/intents/claude-runtime-use-snapshot-tests/intent.md.
This change retires features/steps/claude-runtime-use-snapshot-tests__steps.js.
This change retires .kogen/intents/kogen-publish-claude-code-receipts-atomically/acceptance.feature.
This change retires .kogen/intents/kogen-publish-claude-code-receipts-atomically/controls.json.
This change retires .kogen/intents/kogen-publish-claude-code-receipts-atomically/intent.md.
This change retires features/steps/kogen-publish-claude-code-receipts-atomically__steps.js.
This change retires .kogen/intents/k-consumes-executor-runtime-checks/acceptance.feature.
This change retires .kogen/intents/k-consumes-executor-runtime-checks/intent.md.
This change retires features/steps/k-consumes-executor-runtime-checks__readiness.js.
This change retires .kogen/intents/shipped-adapter-ignores-startup-events/acceptance.feature.
This change retires .kogen/intents/shipped-adapter-ignores-startup-events/controls.json.
This change retires .kogen/intents/shipped-adapter-ignores-startup-events/intent.md.
This change retires features/steps/shipped-adapter-ignores-startup-events__driver/observe_test.go.
This change retires features/steps/shipped-adapter-ignores-startup-events__steps.js.

## Decisions
- The driver of active-runtime-must-be-executable imports github.com/KogenAI/kogen-executor/executor/claudecode instead of the copy (decision: D1, round 1) (constraint: Only the import changes; the scenarios and the other files of that Intent stay byte for byte) (evidence: features/steps/active-runtime-must-be-executable__driver/main.go; features/steps/active-runtime-must-be-executable__steps.js; cli/go.mod) (source: request)
- The 22 Intents that the request names are retired whole: feature, step and driver files, and with them the intent.md and controls.json that describe only those checks (decision: D2, round 1) (constraint: Nothing under features/steps begins with a retired slug and two underscores, folders included) (constraint: The folder cli/internal/claudecode and its Go tests stay) (evidence: features/steps/simplify-kogen__steps.js; features/steps/claude-runtime-use-snapshot-tests__steps.js; features/steps/kogen-publish-claude-code-receipts-atomically__steps.js; features/steps/k-consumes-executor-runtime-checks__readiness.js) (source: request)
- Of the Intents that landed after 3dc1cef only shipped-adapter-ignores-startup-events has scenarios that run, import or read the copy, so it is retired in the same way and the others stay (decision: D3, round 1) (evidence: .kogen/intents/shipped-adapter-ignores-startup-events/acceptance.feature; .kogen/intents/every-stage-runs-one-adapter/acceptance.feature; features/steps/every-stage-runs-one-adapter__steps.js) (source: request)
- A result file is replaced whole or not at all: a failed write of a receipt leaves the old result file byte for byte and no temporary file, and a test in cli/receipt_test.go now covers it (decision: D4, round 1) (constraint: cli/receipt.go does not change) (constraint: The write fails after the temporary file exists, so the test notices both a damaged result and a temporary file that stays) (evidence: cli/receipt.go; cli/receipt_test.go) (source: request)
- Acceptance items 1 to 3 and the two answers of the kept driver are also Go tests in cli that read the checkout and compile the driver without network (decision: D5, round 1) (constraint: The tests write nothing into the checkout) (evidence: test/suite.sh) (source: request)
- The absence of the retired acceptance is a kept scenario and not a one-time proof, because the request asks for it as a lasting Go test (decision: D6, round 1) (assumption: that a lasting check of the retired names is wanted, as the acceptance section of the request says) (source: request)

## Source comparison
- Addressed: Need 1 and acceptance item 3: D1, the replaced driver and the scenario "The kept driver imports the adapter of kogen-executor".
- Addressed: Need 2 to 5 and acceptance item 1: D2, the retirement sentences and the scenario "The 22 named Intents have no acceptance left".
- Addressed: Need 6 and acceptance item 2: D3 and the scenario "The later Intent that tests the copy has no acceptance left".
- Addressed: the kept answers for version `2.1.319` with mode `0755` and `0644`: D5 and the outline "The kept driver answers the <answer> version for an executable of mode <mode>".
- Addressed: the failed write of a receipt: D4 and the outline "The receipt tests notice a failed write that <damage>".
- Omitted: the list of unchanged things asks for no change; the prose above states it.
- Superseded: every scenario of the 23 retired Intents.

## Tests
- The retired Intents have no acceptance.feature and no step or driver files: a new Go test in cli with one case for each of the 23 slugs (integration)
- The kept driver imports the adapter of kogen-executor and not the copy, and compiles as a command inside cli: a new Go test in cli (integration)
- The kept driver answers the adopted version when its executable has mode 0755 and the compiled version when it has mode 0644: the same new Go test runs the compiled command for a home under its temporary folder (integration)
- A failed write of a receipt leaves the old result file byte for byte and no temporary file: a test added to cli/receipt_test.go (regression)
- The readiness checks pass against the adopted kogen-executor: TestClaudeChecks in cli/readiness/readiness_test.go (existing)
- none: no collection scenario, because no operation over records is added or changed

## Feasibility
- none
