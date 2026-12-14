# Protect setup tokens from ANSI output leaks

Slug: kogen-setup-token-ansi-escapes
Model: not applicable — write boundaries affect a stream filter, not a product lifecycle; acceptance exercises the filter across writes and through the final flush.
Acceptance:
- .kogen/intents/kogen-setup-token-ansi-escapes/acceptance.feature
- features/steps/kogen-setup-token-ansi-escapes__steps.js
- features/steps/kogen-setup-token-ansi-escapes__driver/observe_test.go

Fix setup-token screening and parsing in `cli/internal/claudecode/setup_token.go`. Replace raw-byte marker matching with matching that ignores ANSI escapes in the marker, regardless of how writes are divided. Extend parser escape removal to cover ANSI nF escapes and DCS, SOS, PM, and APC strings terminated by ST, without removing adjacent token characters. Add both regressions as Go unit coverage in `cli/internal/claudecode/setup_token_test.go`. No login workflow, runtime or dependency changes are needed.

## Decisions
- When the token screen receives `Your OAuth token` with escape sequences inserted between its characters, including when the marker spans multiple writes, the output ends before `Your OAuth token` and contains no following fake OAuth token. Preserve the output before the marker. (source: request)
- Parsing returns the intact, trimmed fake OAuth token from a setup message containing ANSI nF escapes and ST-terminated DCS, SOS, PM or APC control strings. Preserve existing parsing of plain, wrapped, CSI- and OSC-decorated tokens and existing missing or invalid token behavior. (evidence: cli/internal/claudecode/setup_token.go; cli/internal/claudecode/setup_token_test.go) (source: request)
- Use the existing screen writer and parser boundaries with fake data: `(*tokenScreen).Write([]byte) (int, error)` delivers bytes to the supplied output writer and `flush()` finalizes forwarding; `parseSetupToken(string) string` returns the parsed token or an empty string when there is no valid token. Test without a live runtime, browser or credentials. (evidence: cli/internal/claudecode/setup_token.go; cli/internal/claudecode/setup_token_test.go) (source: request)

## Source comparison
- Addressed: the Request's token-screen scenario title appears verbatim in `acceptance.feature`. Its cases compare the exact prompt before the decorated marker, both in one write and across writes (including an escape split between writes and fake-token bytes in a later write). The raw-byte and single-write-only alternatives are rejected by separate controls. The Decisions and Tests require the same outcome in native Go coverage.
- Addressed: the Request's token-parsing scenario title appears verbatim in `acceptance.feature`. The cases place nF and ST-terminated DCS/APC escapes between token characters, exercise SOS and PM from the problem statement, and assert a literal trimmed token. The controls distinguish leaving the escapes from consuming adjacent token bytes. `cli/internal/claudecode/setup_token_test.go` is the requested unit-test destination; the separate Acceptance Go helper exercises the real code independently of the test names chosen by Build.
- Superseded: the Request identifies the raw-byte scan and incomplete escape stripping in `cli/internal/claudecode/setup_token.go` as defects. The outcome and Decisions replace those behaviors, not the setup command or the existing plain-marker and parsing contracts. The Request identifies `/home/lanes/work.noindex/loops/kogen/cli/internal/claudecode/setup_token.go` and `/home/lanes/work.noindex/loops/kogen/cli/internal/claudecode/setup_token_test.go`; the implementation and test paths above are their repository-relative equivalents.

## Tests
- Decorated marker and token suppression across write boundaries: add coverage to `cli/internal/claudecode/setup_token_test.go` for the forwarded output with an ANSI-decorated marker in a single write and split across writes (unit)
- Escape removal without token corruption: add cases to `TestParseSetupToken` in `cli/internal/claudecode/setup_token_test.go` for nF escapes and ST-terminated DCS, SOS, PM and APC controls adjacent to token characters (unit)

## Feasibility
- Go 1.27.2 ran the existing plain split/whole marker and parser tests successfully in the scratch checkout. Acceptance uses the configured Node/Cucumber runner and an offline Go test overlay to call the real same-package interfaces; no tracked Go source is written by the step.
- Retrieved the XTerm control-sequence reference at https://invisible-island.net/xterm/ctlseqs/ctlseqs.html for the ESC forms of the control-string introducers and ST; the examples use these 7-bit forms.
- evidence: {"id":"setup-token-output-observer","kind":"observer","inputs":["features/steps/kogen-setup-token-ansi-escapes__steps.js","features/steps/kogen-setup-token-ansi-escapes__driver/observe_test.go"],"observers":["features/steps/kogen-setup-token-ansi-escapes__steps.js","features/steps/kogen-setup-token-ansi-escapes__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-setup-token-ansi-escapes__steps.js good","exit":0,"output":"screen: expected output observed\nparser: expected output observed\n"},{"name":"bad","command":"node features/steps/kogen-setup-token-ansi-escapes__steps.js bad","exit":1,"output":"screen: wrong output rejected\nparser: wrong output rejected\n"}]}
