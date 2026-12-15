# Fix empty-secret Claude Code redaction

Slug: kogen-claudecode-redact-empty-secret
Model: not applicable — the end result is a byte transformation; buffering across calls adds no product state or lifecycle change.
Acceptance:
- .kogen/intents/kogen-claudecode-redact-empty-secret/acceptance.feature
- features/steps/kogen-claudecode-redact-empty-secret__steps.js
- features/steps/kogen-claudecode-redact-empty-secret__driver/observe_test.go

Fix the streaming writer in `cli/internal/claudecode/redact.go`. Replace the empty-secret panic and preserve redaction for non-empty secrets across write boundaries. Limit the Build to the writer behavior and focused Go tests. No comments, no fallbacks, no options, nothing beyond the requested outcomes.

## Decisions
- When `newRedactWriter(w, "", mark)` receives `Write(p)` followed by `Flush()`, it writes `p` verbatim to `w` without panicking and without inserting `mark`. (evidence: cli/internal/claudecode/redact.go) (source: request)
- When `newRedactWriter(w, secret, mark)` receives a non-empty `secret` (including split across consecutive `Write` calls), `Write` and `Flush` replace every occurrence of `secret` with `mark`. Match the concatenated input bytes left to right without overlap; preserve unmatched bytes and write each replacement literally, without treating marker bytes as input to a later match. (evidence: cli/internal/claudecode/redact.go) (source: request)
- The acceptance boundary is `newRedactWriter(w io.Writer, secret, mark string) *redactWriter`, `Write(p []byte) (int, error)` in chunk order, then `Flush() error`. With an in-memory destination, both operations succeed and the final bytes are compared exactly. No provider, credential, or session setup is needed. (evidence: cli/internal/claudecode/redact.go; cli/internal/claudecode/session.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library. Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries. No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Addressed: Problem and Wanted 1 map to the first Decision and the empty-secret scenario in `acceptance.feature`. It exercises `newRedactWriter(&out, "", "[redacted]")`, writes a nonempty payload once and compares exactly what reaches the destination after flush. The request reports `go test -v ./internal/claudecode -run TestReproEmptySecretRedact` from `cli` at `72ebced`, with `panic: runtime error: slice bounds out of range [:66] with capacity 65`; it does not give the original payload. The supplied observer uses a local synthetic payload and does not depend on the historical test name or a Build-authored test.
- Superseded: when `r.secret` is empty, `bytes.ReplaceAll(buf, r.secret, r.mark)` inserts markers and `keep := min(len(r.secret)-1, len(buf))` computes a negative `keep` in the reported code. The empty-secret Decision replaces that path with verbatim output.
- Addressed: Wanted 2 maps to the non-empty Decision and the repeated and literal-marker scenarios. They compare the entire finished output including unmatched and trailing bytes; complete and split occurrences are replaced and bytes introduced by replacing a match are not matched again.
- Addressed: the three owner decisions and Not wanted remain in Decisions and the scope paragraph. The caller in `session.go` and the runner and protection in `.kogen/project.yaml` need no changes. No library or compatibility path is added.

## Tests
- Empty secret does not panic, change bytes, or insert a marker: add a focused Go regression for Write followed by Flush (regression)
- Non-empty secret replaces every complete and split match and preserves unmatched bytes: add focused Go coverage and compare finished output in the repeated-secret scenario (unit)
- Replacements are literal output, not future matching input: compare finished bytes in the literal-marker scenario (scenario)

## Feasibility
- Go 1.27.2, Node v24.21.0 and the configured Cucumber location were available. The offline package test binary compiled and ran the existing anchored `TestParseSetupToken` with explicit run and pass records. (tool and package probes: exit 0)
- The formatted final observer compiled offline with a temporary Go overlay, accepted real matching output on the unchanged package, and rejected a wrong expectation for the split occurrence without relying on the empty-secret panic. (observer: good exit 0, bad exit 1)
- `controls.json` was generated from the local writer and the exact scenario steps as scratch-only correct and wrong overlays; these are proof inputs, not production edits. (generation probe: exit 0)
- evidence: {"id":"redact-writer-observer","kind":"observer","inputs":["features/steps/kogen-claudecode-redact-empty-secret__steps.js","features/steps/kogen-claudecode-redact-empty-secret__driver/observe_test.go"],"observers":["features/steps/kogen-claudecode-redact-empty-secret__steps.js","features/steps/kogen-claudecode-redact-empty-secret__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-claudecode-redact-empty-secret__steps.js good","exit":0,"output":"Redact writer output matched\n"},{"name":"bad","command":"node features/steps/kogen-claudecode-redact-empty-secret__steps.js bad","exit":1,"output":"Redact writer output mismatch detected\n"}]}
