# Redact secrets in attached curl headers

Slug: kogen-claudecode-redact-attached-headers
Model: not applicable — redaction is a stateless string transformation.
Acceptance:
- .kogen/intents/kogen-claudecode-redact-attached-headers/acceptance.feature
- features/steps/kogen-claudecode-redact-attached-headers__steps.js
- features/steps/kogen-claudecode-redact-attached-headers__driver/observe_test.go

Fix Claude Code command redaction for unquoted attached curl header values containing shell-escaped spaces. Replace the partial redaction that leaves secret fragments in the log. Preserve the following URL and leave non-secret headers intact. Other redaction behavior remains unchanged.

## Decisions
- Apply the existing curl header secret classification to the header name after `-H` or `--header=`. For a secret header, replace the entire value with `[redacted]`, including text after shell-escaped spaces and the Authorization scheme within the value. Preserve the flag, header name, colon, and everything after the header argument; an unescaped space before the URL ends that argument. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- Leave the non-secret attached Accept and User-Agent examples byte for byte unchanged, including the backslash and escaped space. Do not change the treatment of existing quoted headers or unrelated redaction forms. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- The unit boundary is `redactSecrets(s string, envValues []string) string`, with `nil` environment values for these fixtures. Acceptance observes the map returned by `(*session).toolArguments(input any) any` for an empty session and a `map[string]any` containing just a `command` string, the same arguments boundary used for Claude Code tool calls. The curl strings are data, not commands to execute. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/stream.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: Wanted 1 and 2 are the short and equals-attached long Authorization scenarios in `acceptance.feature`, with the exact request commands and URL. Wanted 3 is the API-key scenario, comparing the entire command so neither value fragment can remain and the URL must survive. Wanted 4 is the Accept and User-Agent scenarios, which compare the original strings byte for byte.
- Superseded: The partial-redaction result in the Problem report is replaced by the full-value masking specified in Decisions and the secret-header scenarios. The reported `ff2a807` invocation `go test ./internal/claudecode -run TestReproAttachedHeaders -v` is historical reproduction evidence, not an acceptance prerequisite; acceptance observes the real command summary independently of Build's test names.
- Addressed: Decisions carry all three named owner decisions and the Not wanted restrictions. No dependency, protected-path edit, or unrelated redaction change is required.

## Tests
- Attached short Authorization redaction: add a focused `redactSecrets` case in `cli/internal/claudecode/arguments_redaction_test.go` for the supplied short-flag reproducer (regression)
- Equals-attached long Authorization redaction: cover the supplied long-flag reproducer in the same focused coverage (regression)
- Complete API-key value redaction: cover the supplied multi-part value in the same focused coverage (regression)
- Unchanged non-secret headers: cover both supplied public examples in the same focused coverage (unit)
- Recorded tool arguments: compare the full logged command on all five inputs through the tool arguments boundary in `acceptance.feature` (scenario)
- Unrelated redaction: retain existing user/proxy credential and dotted-name coverage in `cli/internal/claudecode/arguments_redaction_test.go` (existing)

## Feasibility
- Go 1.27.2 and Node v24.21.0 are available. The unchanged package compiled offline and the focused dotted-name test passed. (probe: exit 0)
- The final observer compiled and ran its own test on the unchanged tree using a temporary Go overlay. It accepted the preserved User-Agent command and rejected a wrong redacted expectation with a command summary mismatch, not a harness failure. (probe: control exits 0 and 1 as expected)
- Generated the bounded implementation controls against the inspected `arguments.go` in a scratch probe. (probe: exit 0)
- evidence: {"id":"attached-header-summary-observer","kind":"observer","inputs":["features/steps/kogen-claudecode-redact-attached-headers__steps.js","features/steps/kogen-claudecode-redact-attached-headers__driver/observe_test.go"],"observers":["features/steps/kogen-claudecode-redact-attached-headers__steps.js","features/steps/kogen-claudecode-redact-attached-headers__driver/observe_test.go"],"checks":[{"name":"good","command":"printf '%s\\n' '{\"input\":\"curl -HUser-Agent:my\\\\ agent https://example.com\",\"want\":\"curl -HUser-Agent:my\\\\ agent https://example.com\"}' | node features/steps/kogen-claudecode-redact-attached-headers__steps.js","exit":0,"output":"Command summary matched\n"},{"name":"bad","command":"printf '%s\\n' '{\"input\":\"curl -HUser-Agent:my\\\\ agent https://example.com\",\"want\":\"curl -HUser-Agent:[redacted] https://example.com\"}' | node features/steps/kogen-claudecode-redact-attached-headers__steps.js","exit":1,"output":"Command summary mismatch detected\n"}]}
