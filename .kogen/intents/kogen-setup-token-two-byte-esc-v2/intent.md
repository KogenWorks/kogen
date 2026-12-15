# Strip two-byte ESC sequences from setup tokens

Slug: kogen-setup-token-two-byte-esc-v2
Model: not applicable — this is a stateless string transformation.
Acceptance:
- .kogen/intents/kogen-setup-token-two-byte-esc-v2/acceptance.feature
- features/steps/kogen-setup-token-two-byte-esc-v2__steps.js
- features/steps/kogen-setup-token-two-byte-esc-v2__driver/observe_test.go

Fix `parseSetupToken` so terminal decoration neither hides the OAuth marker nor corrupts the token. Confine Build edits to `cli/internal/claudecode/setup_token.go` and `cli/internal/claudecode/setup_token_test.go`. No comments, no fallbacks, no options, nothing beyond the outcomes below. Do not edit the existing screen scanner, login flow, drivers or configured checks.

## Decisions
- `parseSetupToken(string) string` strips every two-byte 7-bit ESC sequence consisting of ESC followed by a byte in `0x30..0x7e` inclusive other than `[`, `]`, `P`, `X`, `^`, or `_`, before locating `tokenMarker` and assembling the token. (source: request)
- Preserve existing removal of CSI, OSC, DCS, SOS, PM, APC and intermediate-byte ESC sequences, including the longer forms' existing terminator handling. The six introducers do not count as standalone two-byte escapes. (evidence: cli/internal/claudecode/setup_token.go; cli/internal/claudecode/setup_token_test.go) (source: request)
- Preserve token extraction and validation apart from the new escape removal: find the first marker line, trim and join following token lines, retain the existing blank-line and storage-message stopping rules, and return an empty string if no valid ASCII token is found. (evidence: cli/internal/claudecode/setup_token.go; cli/internal/claudecode/setup_token_test.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library. Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- For the owned acceptance observer only, Shape chose the test name `TestAcceptanceSetupTokenTwoByteESC` and fixture transport key `KOGEN_SETUP_TOKEN_TWO_BYTE_CASES`. Neither is a product API or setting; the asserted outcome is the exact parser result. (evidence: ran `node features/steps/kogen-setup-token-two-byte-esc-v2__steps.js good`) (assumption: The request does not address these observer identifiers, and the successful probe does not show either identifier.) (source: request)

## Source comparison
- Addressed: Wanted 1 maps to the inclusive byte range and six exclusions in Decisions and to the final-byte boundary and incomplete-control cases in `acceptance.feature`. Wanted 2's complete reported message and exact synthetic token are exercised by the reported-message case, with JSON escapes decoded to the original bytes. Longer escape and invalid-token preservation are executable in the same scenario and covered by the retained parser unit cases in Tests.
- Superseded: the Problem's omission of two-byte escapes in the parser is replaced by the Decisions and regression scenario. The held item `1f7b9da2` (`kogen-setup-token-two-byte-esc`) is replaced by this Intent. Attempt `ff9731cd-d01c-4b19-94ec-02aa68ece4b5` reported `still failing: verification` after an unrelated driver edit; attempt `9d3c7dc3-e793-480c-b5c2-a7caec41c5e9` passed Build and Review and then reported `3836 steps (3831 passed, 4 skipped, 1 failed)` with `ECONNREFUSED 127.0.0.1:1455` on eu-lanes. Those are historical observations, not requirements to fix the driver or network recheck. The Build scope and the new offline owned acceptance files do not change either.
- Addressed: the Request's three owner decisions and Not wanted restrictions are carried in Decisions and the scope paragraph. No protected implementation edit is needed; the Intent and its owned acceptance artifacts are frozen at approval under the supplied protection contract.

## Tests
- Remove short escapes before marker detection and token assembly: add the reported regression and final-byte range boundary cases to `TestParseSetupToken` in `cli/internal/claudecode/setup_token_test.go` (regression)
- Preserve longer escape removal: retain CSI, OSC, intermediate-byte ESC, DCS, SOS, PM and APC coverage in `TestParseSetupToken` (existing)
- Preserve invalid-token handling: retain the missing marker, missing token, incomplete CSI and disallowed-character cases in `TestParseSetupToken` (existing)
- Verify exact parser results independently of Build's unit tests: the acceptance scenario passes the reported message, final-byte cases, longer controls and invalid cases to the real parser (scenario)

## Feasibility
- Go 1.27.2 and Node v24.21.0 were available. The unchanged `TestParseSetupToken` passed offline. The configured Node/Cucumber runner uses the owned step to invoke the Go test in `cli`; the Go module cache must already be populated. The overlay adds only the owned same-package test in memory from the checkout's perspective and uses an environment temp directory. The test receives synthetic input only; no runtime installation, credentials, login or network is needed.
- The exact observer reported a match on the known-good fixture (exit 0) and a mismatch on the known-bad fixture (exit 1). The latter passes the first comparison but fails the invalid-token comparison.
- evidence: {"id":"two-byte-esc-observer","kind":"observer","inputs":["features/steps/kogen-setup-token-two-byte-esc-v2__steps.js","features/steps/kogen-setup-token-two-byte-esc-v2__driver/observe_test.go"],"observers":["features/steps/kogen-setup-token-two-byte-esc-v2__steps.js","features/steps/kogen-setup-token-two-byte-esc-v2__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-setup-token-two-byte-esc-v2__steps.js good","exit":0,"output":"Exact parser results matched\n"},{"name":"bad","command":"node features/steps/kogen-setup-token-two-byte-esc-v2__steps.js bad","exit":1,"output":"Wrong parser result rejected\n"}]}
