# Redact user and proxy passwords

Slug: kogen-redact-user-and-proxy-flags
Model: not applicable — redacting a command string is a stateless transformation.
Acceptance:
- .kogen/intents/kogen-redact-user-and-proxy-flags/acceptance.feature
- features/steps/kogen-redact-user-and-proxy-flags__steps.js
- features/steps/kogen-redact-user-and-proxy-flags__driver/observe_test.go

Fix `redactSecrets` in `cli/internal/claudecode/arguments.go` so Claude Code command summaries do not expose passwords supplied with attached `-u`, equals-form `--user`, or `-U` and `--proxy-user`. Preserve existing redaction and non-secret options. Add focused Go unit tests in `cli/internal/claudecode`. No comments, no fallbacks, no options, nothing beyond these outcomes.

## Decisions
- Cover `-u` with a directly attached credential, `--user` with an equals separator, `-U` with a separate, directly attached or equals-form credential, and `--proxy-user` with a separate, directly attached or equals-form credential. For these forms, replace the password after the first colon with `[redacted]` for unquoted and single- or double-quoted credentials, including a quoted joined option token. Preserve the username, colon, flag, separator, quotes and unrelated command text. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- Keep existing behavior for separate `-u` and `--user` credentials, URL passwords, headers, and non-secret options. Only the missing flag forms change; existing redaction rules still apply. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- The unit boundary is `redactSecrets(s string, envValues []string) string`. The scenario passes one `map[string]any` containing the `command` string to `(*session).toolArguments(input any) any` with no adapter environment, and compares the complete one-field summary map with the expected command string. Commands in the fixture are data, never executed. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/stream.go) (source: request)
- Shaper choice for protected acceptance only: `TestAcceptanceUserProxySummaries` names the supplied observer, and `KOGEN_USER_PROXY_SUMMARY_FIXTURE` points it at the scenario's temporary input and expected output. Neither is a product interface or a requirement on Build's unit tests. (source: request)
- [all components] Every model call goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. This change adds no model calls. (source: request)
- [all repositories] Reusable modules come before extracting a library. This change extracts no library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [kogen] No hard limits on time, size or tries; only soft targets. This change adds no product limits. (source: request)

## Source comparison
- Addressed: Wanted 1 and the four reported `TestReproArgs` inputs from `d8052c7` map to literal input and output rows in `acceptance.feature`. The flag-form decision and the same scenario cover separate, directly attached and equals-form credentials for both proxy flags, including quoted spellings. The scenario also carries the literal user examples from Wanted 1 and 2.
- Addressed: Wanted 2 maps to the preservation decision and the separate server credential, URL, Authorization header and non-secret option rows. These compare full strings, so losing command text, quotes or option values is not a pass.
- Addressed: Wanted 3 maps to focused native unit coverage of all four named forms under `cli/internal/claudecode`; acceptance checks the summary independently of the unit-test name chosen by Build.
- Superseded: the problem report identifies the credential matcher in `cli/internal/claudecode/arguments.go` as covering only separated server credentials. The credential-form decision expands only that coverage; no previously supported form is retired.
- Addressed: the Request's four owner decisions and “Not wanted” carry through to Decisions and the scope paragraph. No production change outside the redaction fix and its unit coverage is required; the scenario uses an isolated overlay and does not change module pins, protected paths, runner configuration or dependencies.

## Tests
- Attached short user credentials and equals-form long user credentials: verify literal redacted output for attached `-u` and `--user=` under `cli/internal/claudecode`, including quoted values (unit)
- Proxy credentials: verify literal redacted output for separate, directly attached and equals-form `-U` and `--proxy-user` under `cli/internal/claudecode`, including quoted values (unit)
- Existing server, URL and header redaction and non-secret options: compare full command summaries in the preservation rows of `acceptance.feature` (scenario)

## Feasibility
- Go 1.27.2 and Node v24.21.0 were available and `go list ./internal/claudecode` resolved the local package. The offline Go test binary compiled and ran the existing `TestParseSetupToken`; the real runner printed `=== RUN   TestParseSetupToken` and `--- PASS: TestParseSetupToken (0.00s)` for the anchored filter. (probe: exit 0)
- The installed `curl --manual` confirmed that short values can be directly attached, that a long option takes its attached value after `=`, and that `--user` splits credentials on the first colon. This documents curl execution syntax; the requested direct long proxy attachment is covered as text redaction, not as a claim about curl execution. No curl process or network endpoint is needed during acceptance. (probe: exit 0)
- The final protected observer ran against actual local summaries of fake inputs, accepted the matching fixture, and rejected the mismatched fixture. Its temporary Go overlay compiles the protected observer into the package without modifying tracked production files or requiring a Build-authored test name. (probes: exits 0 and 1 as expected)
- evidence: {"id":"command-summary-observer","kind":"observer","inputs":["features/steps/kogen-redact-user-and-proxy-flags__steps.js","features/steps/kogen-redact-user-and-proxy-flags__driver/observe_test.go"],"observers":["features/steps/kogen-redact-user-and-proxy-flags__steps.js","features/steps/kogen-redact-user-and-proxy-flags__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-redact-user-and-proxy-flags__steps.js good","exit":0,"output":"Command summaries matched\n"},{"name":"bad","command":"node features/steps/kogen-redact-user-and-proxy-flags__steps.js bad","exit":1,"output":"Command summary mismatch detected\n"}]}
