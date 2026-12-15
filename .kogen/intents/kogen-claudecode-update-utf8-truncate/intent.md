# Preserve UTF-8 in Claude Code update refusals

Slug: kogen-claudecode-update-utf8-truncate
Model: not applicable — the lookup formats one response without a state transition.
Acceptance:
- .kogen/intents/kogen-claudecode-update-utf8-truncate/acceptance.feature
- features/steps/kogen-claudecode-update-utf8-truncate__steps.js
- features/steps/kogen-claudecode-update-utf8-truncate__driver/observe_test.go

Replace the byte-based snippet cutoff in `cli/internal/claudecode/update.go:374-377` with a 40-rune cutoff for malformed `/latest` answers. Valid versions are still accepted. Add no comments, fallbacks, options, or unrelated changes.

## Decisions
- For a successful HTTP `GET /latest` response that is not a version after trimming, `(*adapter).lookupLatest(context.Context) (version, why string)` returns an empty version and `malformed answer: <origin>/latest did not answer a version like 2.1.319: <quoted snippet>` as `why`. The snippet contains the first 40 runes of the trimmed answer followed by `...` only if there are more than 40 runes; it never splits a valid UTF-8 character. At 40 runes or fewer, quote the whole trimmed answer without added ellipsis. (evidence: cli/internal/claudecode/update.go) (source: request)
- Valid version responses continue to be accepted unchanged: the lookup returns the trimmed version and an empty reason. (evidence: cli/internal/claudecode/update.go) (source: request)
- [all components] Every model call goes through kogen-executor and its subscription sign-ins. No component other than kogen-executor calls a model provider's API or reads a provider API key. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Reusable modules inside the repository come before extracting a library; this change needs no new library. (source: request)
- [all repositories] Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (`commit.gpgsign` set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. The 40-rune display rule is not a limit on job progress. (source: request)

## Source comparison
- Addressed: Wanted 1 and the `ff2a807` `TestReproUTF8Slice` input are carried by `reported-split` in `acceptance.feature`. That case expects the intact 40th rune plus `...` in the full refusal instead of the reported `\xc3` escape. The local fixture supplies the origin; the historical ephemeral port is not a product literal. `exactly-40-multibyte` checks that a byte count over 40 alone does not add an ellipsis.
- Addressed: Wanted 2 and 3 map to `39-ascii`, `40-ascii`, and `41-ascii`, which cover the trimmed boundary and its neighbors. Wanted 4 maps to `version`, which serves `2.1.319` and expects that version with no refusal. The Decisions specify the diagnostic envelope and the accepted-version result.
- Superseded: the `answer[:40]` cutoff described in the Problem is replaced only for the malformed response snippet. Kogen's no-hard-limits principle is stated above. The pre-existing transport deadline and response read bound in `cli/internal/claudecode/update.go` are not requirements or acceptance expectations for this formatting fix. The Not wanted exclusions and other owner decisions remain in the scope and Decisions above; no dependency, check, or protected-file change is required.

## Tests
- Non-version UTF-8 text exceeding 40 runes: add a focused lookup regression to `cli/internal/claudecode/update_test.go` asserting the intact quoted snippet and ellipsis (regression)
- Non-version ASCII and multibyte text at or below the rune threshold: cover complete trimmed snippets without an ellipsis in the lookup test (integration)
- Non-version ASCII above the threshold: cover the quoted 40-rune snippet with an ellipsis in the lookup test (integration)
- Valid version response: cover the unchanged version and empty refusal in the lookup test (integration)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber runner are available (tool discovery: exit 0, 0.1 s); `TestNewerComparesNumbers` passed with Go module downloads disabled (exit 0, 3.0 s). The acceptance step uses the offline Go toolchain and a temporary test overlay to call the unexported lookup without changing product code or relying on tests added by Build. The fixture uses the existing `KOGEN_CLAUDE_CODE_URL` loopback seam in `cli/internal/claudecode/runtime.go`.
- Confirmed the supplied response has 42 runes and 45 bytes, with the 40th byte the first byte of `é`. The adjacent ASCII cases have 39, 40 and 41 trimmed runes; the Go observer is formatted (exit 0, 0.3 s). Generated the scratch implementation controls against the inspected source (exit 0, 0.3 s).
- The observer probes observed both expected outcomes (exit 0, 3.8 s) and rejected both incorrect expectations (exit 1, 3.2 s) using actual Go test output from the unchanged product code.
- evidence: {"id":"latest-lookup-observer","kind":"observer","inputs":["features/steps/kogen-claudecode-update-utf8-truncate__steps.js","features/steps/kogen-claudecode-update-utf8-truncate__driver/observe_test.go"],"observers":["features/steps/kogen-claudecode-update-utf8-truncate__steps.js","features/steps/kogen-claudecode-update-utf8-truncate__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-claudecode-update-utf8-truncate__steps.js good","exit":0,"output":"TestAcceptanceLatestResponse: both expected outcomes accepted\n"},{"name":"bad","command":"node features/steps/kogen-claudecode-update-utf8-truncate__steps.js bad","exit":1,"output":"TestAcceptanceLatestResponse: both incorrect expectations rejected\n"}]}
