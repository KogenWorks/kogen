# Reject non-local Claude Code receipt run IDs

Slug: kogen-receipt-reject-nonlocal-run-id-v2
Model: not applicable — a lexical check gates each receipt write without changing the receipt lifecycle
Acceptance:
- .kogen/intents/kogen-receipt-reject-nonlocal-run-id-v2/acceptance.feature
- features/steps/kogen-receipt-reject-nonlocal-run-id-v2__steps.js
- features/steps/kogen-receipt-reject-nonlocal-run-id-v2__driver/observe_test.go

`claudeCodeReceipts.stamp(project string) error` in `cli/receipt.go` currently joins the recorded run ID into the result path without validating it. This change limits which IDs can select a receipt file; it does not change receipt capture, the engine callers, or how a valid receipt is published. (evidence: cli/receipt.go; cli/engine.go)

## Decisions
- `claudeCodeReceipts.stamp` ignores any `id` where `id == ""`, `id == "."`, `id == ".."`, `!filepath.IsLocal(id)`, or `filepath.Base(id) != id`, leaving any `result.json` outside `.kogen/local/runs/<single-segment>/result.json` unchanged. An ignored entry contributes no error and does not prevent other entries from being stamped. This is a lexical run-ID guard, not a change to symlink handling. (source: request)
- For a valid single-segment run ID, continue stamping `claude_code_version` and `claude_code_source` into `.kogen/local/runs/<id>/result.json`, preserving other fields and existing publication behavior. (evidence: cli/receipt.go; cli/receipt_test.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library. Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. Limit product and unit-test edits to `cli/receipt.go` and `cli/receipt_test.go`; the Intent and its own acceptance artifacts are separate. No pre-fix reproduction is wanted, only verification of the fixed guard. (source: request)

## Source comparison
- Addressed: Wanted 1 maps to the first Decision and the acceptance scenario, including every listed rejection predicate. The scenario invokes the real `stamp` only after confirming the guard is present and checks the seeded out-of-scope files byte for byte. It does not exercise unchecked writes on the old tree. The prior Shape attempt explains the fixed-only verification requirement; it is not a dependency, and no question remains.
- Addressed: Wanted 2 maps to the second Decision and the same scenario. Each invocation also includes a valid ID and verifies both exact receipt fields and the original result field. Wanted 3 maps to the focused Go unit tests below and to all four supplied ignored IDs in the feature table, alongside the other stated lexical cases and a valid ID.
- Superseded: the unchecked path selection in `cli/receipt.go`, not the receipt capture or publication path for valid IDs. The three recorded owner decisions and Not wanted are carried above. No requested outcome is omitted, and the scoped edits do not touch protected paths. (evidence: cli/receipt.go; cli/receipt_test.go; .kogen/project.yaml)

## Tests
- Ignored IDs leave files unchanged: add focused `stamp` unit cases in `cli/receipt_test.go` for the supplied ignored IDs in the feature, using temporary files and verifying their original contents on the fixed implementation. (unit)
- A valid single-segment ID still receives both receipt values: cover this through `stamp` in `cli/receipt_test.go` and retain the existing ownership and publication tests. (unit)
- Ignored IDs do not change out-of-scope receipts or interfere with a valid receipt in the same pass: run the feature against `stamp` using isolated local result files, without exercising the unguarded path. (integration)

## Feasibility
- Go 1.27.2 and Node v24.21.0 were present; the named `TestClaudeCodeReceiptsOwnStartIdentity` baseline test ran and passed with Go JSON output (probe: exit 0, 52.6 s). The acceptance needs Go with cached CLI modules and the configured Node/Cucumber runner, not network access or a provider sign-in.
- Generated one fixed guard overlay and two wrong overlays that keep the guard and either return an error or omit a valid receipt field (generation probe: exit 0). Node syntax, Go formatting, and the initial observer controls passed (probe: exit 0, 41.4 s, including the bad control's expected exit 1). The source preflight keeps invalid IDs out of the unguarded baseline; the controls exercise the file assertions independently of that baseline failure.
- The first readiness run timed out while running the package-wide observer command. The observer now compiles only the receipt source and the Intent-owned driver; the unrelated executor factory is not called. The narrower observer accepted the good control and rejected both incorrect outcomes in a scratch run (probe: exit 0, 154.4 s combined).
- evidence: {"id":"receipt-guard-observer","kind":"observer","inputs":[".kogen/intents/kogen-receipt-reject-nonlocal-run-id-v2/controls.json"],"observers":["features/steps/kogen-receipt-reject-nonlocal-run-id-v2__steps.js","features/steps/kogen-receipt-reject-nonlocal-run-id-v2__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-receipt-reject-nonlocal-run-id-v2__steps.js good","exit":0,"output":"Accepted the guard and both receipt fields\n"},{"name":"bad","command":"node features/steps/kogen-receipt-reject-nonlocal-run-id-v2__steps.js bad","exit":1,"output":"Rejected an error on ignored IDs and a missing receipt field\n"}]}
