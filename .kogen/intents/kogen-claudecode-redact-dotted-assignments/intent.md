# Redact dotted secret-pair assignments

Slug: kogen-claudecode-redact-dotted-assignments
Model: not applicable — redaction is a stateless string transformation.
Acceptance:
- .kogen/intents/kogen-claudecode-redact-dotted-assignments/acceptance.feature
- features/steps/kogen-claudecode-redact-dotted-assignments__steps.js
- features/steps/kogen-claudecode-redact-dotted-assignments__driver/observe_test.go

Fix Claude Code assignment redaction so dotted secret-pair values no longer leak into tool command summaries. No comments, no fallbacks, no options, nothing beyond the requested outcomes and their regression coverage.

## Decisions
- Apply existing secret-pair classification to the full dotted name of an equals assignment, including names with more than two segments. Replace only the value with `[redacted]`, preserving the name and equals sign. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- When the assignment is nested after a non-secret flag and an equals sign, redact the inner secret value without changing the enclosing flag or either equals sign. (evidence: cli/internal/claudecode/arguments.go) (source: request)
- Leave dotted non-secret assignments unchanged, including names exempt by their final word and names that contain no secret pair or word. Keep the existing classification and unrelated redaction behavior, including whitespace-separated options and colon pairs. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/arguments_redaction_test.go) (source: request)
- The unit boundary is `redactSecrets(s string, envValues []string) string`, with `nil` environment values for these fixtures. The scenario observes the full map returned by `(*session).toolArguments(input any) any` for an empty session and a `map[string]any` with a single `command` string. The strings are data, not commands to execute. (evidence: cli/internal/claudecode/arguments.go; cli/internal/claudecode/stream.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)

## Source comparison
- Addressed: Wanted 1 and the Problem's standalone reproducers map to the first four rows in `acceptance.feature`, covering all three simple pair names and the qualified signing pair. Wanted 2 and the nested reproducer map to row five, preserving the enclosing flag. Wanted 3 maps to the last two rows, preserving the exempt path and unrelated version assignments byte for byte.
- Superseded: The leak reported on `2db6b4f` is replaced by classifying the full name rather than the suffix after the dot. The historical `go test -v ./internal/claudecode -run TestReproDottedPairAssignment` invocation in `cli` is reproduction evidence, not an acceptance prerequisite; the scenario observes the real summary independently of Build's test names.
- Addressed: The three named owner decisions and “Not wanted” restrictions carry through in Decisions. No dependency, protected path, tooling policy or unrelated redaction change is required.

## Tests
- Standalone dotted secret-pair assignment leak: extend the focused table-driven coverage in `cli/internal/claudecode/arguments_redaction_test.go` to compare the full `redactSecrets` output for the four requested names (regression)
- Nested assignment leak: cover the requested assignment after the non-secret flag in the same focused coverage (regression)
- Non-secret dotted assignments: cover both requested unchanged outputs in the same focused coverage (unit)
- Existing dotted options and colon pairs: keep `TestRedactDottedNames` and its coverage (existing)
- Tool command summaries: compare the full returned summary for every row in `acceptance.feature` (scenario)

## Feasibility
- Go 1.27.2 and Node v24.21.0 are available. An exploratory test filter matched no tests; the anchored run of `TestRedactDottedNames` and `TestRedactUserProxyCredentials` showed actual named runs and passes on the unchanged tree. (probes: exit 0)
- The formatted observer compiled offline using a temporary Go overlay. It accepted two unchanged summaries and rejected a wrong expectation in the second row, without requiring the fix. (probe: control exits 0 and 1 as expected)
- A scratch probe generated the correct and wrong overlays in `controls.json`. (probe: exit 0)
- evidence: {"id":"assignment-summary-observer","kind":"observer","inputs":["features/steps/kogen-claudecode-redact-dotted-assignments__steps.js","features/steps/kogen-claudecode-redact-dotted-assignments__driver/observe_test.go"],"observers":["features/steps/kogen-claudecode-redact-dotted-assignments__steps.js","features/steps/kogen-claudecode-redact-dotted-assignments__driver/observe_test.go"],"checks":[{"name":"good","command":"printf '%s\\n' '[{\"input\":\"api.version=2\",\"summary\":\"api.version=2\"},{\"input\":\"api.key.path=/tmp/key\",\"summary\":\"api.key.path=/tmp/key\"}]' | node features/steps/kogen-claudecode-redact-dotted-assignments__steps.js","exit":0,"output":"Command summaries matched\n"},{"name":"bad","command":"printf '%s\\n' '[{\"input\":\"api.version=2\",\"summary\":\"api.version=2\"},{\"input\":\"api.key.path=/tmp/key\",\"summary\":\"api.key.path=[redacted]\"}]' | node features/steps/kogen-claudecode-redact-dotted-assignments__steps.js","exit":1,"output":"Command summary mismatch detected\n"}]}
