# Redact values under dotted secret names

Slug: kogen-redact-dotted-secret-names
Model: not applicable — redaction is a stateless string transformation.
Acceptance:
- .kogen/intents/kogen-redact-dotted-secret-names/acceptance.feature
- features/steps/kogen-redact-dotted-secret-names__steps.js
- features/steps/kogen-redact-dotted-secret-names__driver/observe_test.go

Fix `redactSecrets` in `cli/internal/claudecode/arguments.go` so secret values under dotted flags and dotted key-value pairs no longer appear in Claude Code tool command summaries. No comments, no fallbacks, no options, nothing beyond the outcomes below and their regression coverage.

## Decisions
- For a dotted option flag followed by a whitespace-separated value, replace the value with `[redacted]` when the full flag name and value satisfy `secretNamed`. Preserve the flag, separator and unrelated text, using the existing option value formatting. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/claudecode.go) (source: request)
- For a dotted key in a colon-separated pair, replace the value with `[redacted]` when the full key and value satisfy `secretNamed`, whether the key is quoted or unquoted. Preserve key spelling, separators, existing value quotes, and unrelated text. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/claudecode.go) (source: request)
- Non-secret dotted flags and pairs stay unredacted. Do not change the secret classifier, other redaction rules, or the handling of structured JSON keys, headers or equals assignments. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- The unit boundary is `redactSecrets(s string, envValues []string) string` with `nil` environment values. Acceptance exercises the existing summary entry point `(*session).toolArguments(input any) any` with an empty session and a one-field `map[string]any` containing the `command` string, and compares the entire returned summary map. The command strings are data, not commands to execute. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/stream.go) (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)

## Source comparison
- Addressed: The Problem's combined reproducer is the first row in `acceptance.feature`, with both values replaced and the rest of the command intact. `go -C cli test -v -run TestReproDottedOptionAndPairRedaction ./internal/claudecode` is the reported reproduction command, not a required test name; the protected scenario observes the summary independently of Build's test names.
- Addressed: Wanted 1 maps to the dotted-option decision and the two secret flag spellings in `acceptance.feature`. Wanted 2 maps to the colon-pair decision and the quoted and unquoted secret keys in the same scenario. Wanted 3 maps to the non-secret decision and the final two rows, checked as exact, unchanged strings.
- Superseded: The failure to recognize dotted names in the `reOption` and `rePair` paths of `cli/internal/claudecode/arguments.go` is replaced by recognition of dotted names; existing classification and unrelated redactions remain unchanged.
- Addressed: The Request's four owner decisions carry through to Decisions, and its “Not wanted” restrictions carry through to the scope paragraph. The fix and focused native tests do not require changes to dependencies, protected paths, runner configuration or delivery policy.

## Tests
- Reported combined leak: add a focused regression reproducing the exact combined input in the package's existing `arguments_redaction_test.go` and comparing the whole returned string (regression)
- Secret dotted flags: cover both requested option names in the focused `redactSecrets` tests (unit)
- Secret dotted pairs: cover the quoted and unquoted dotted keys in the focused `redactSecrets` tests (unit)
- Non-secret dotted flags and pairs: cover the two unchanged outputs in the focused `redactSecrets` tests (unit)
- Tool command summaries: compare the complete summary for each row in `acceptance.feature` through the summary entry point (scenario)

## Feasibility
- Go 1.27.2 and Node v24.21.0 are available. The offline Claude Code package run of the existing `TestRedactUserProxyCredentials` showed the anchored test selection and verbose run/pass lines on the unchanged tree. (probes: exit 0)
- The protected Go test is formatted and compiles into the real package via an offline temporary overlay. The final observer accepted the two unchanged, non-secret summaries and rejected the same inputs with intentionally wrong expectations, reaching the comparison without depending on the fix. (probe: control exits 0 and 1 as expected)
- A scratch probe generated the bounded correct and wrong overlays in `controls.json`. (probe: exit 0)
- evidence: {"id":"dotted-summary-observer","kind":"observer","inputs":["features/steps/kogen-redact-dotted-secret-names__steps.js","features/steps/kogen-redact-dotted-secret-names__driver/observe_test.go"],"observers":["features/steps/kogen-redact-dotted-secret-names__steps.js","features/steps/kogen-redact-dotted-secret-names__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-redact-dotted-secret-names__steps.js good","exit":0,"output":"Command summaries matched\n"},{"name":"bad","command":"node features/steps/kogen-redact-dotted-secret-names__steps.js bad","exit":1,"output":"Command summary mismatch detected\n"}]}
