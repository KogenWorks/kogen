# Reject Claude auth status outside a JSON object

Slug: kogen-claude-readiness-reject-null-json
Model: not applicable — this is stateless classification of an auth status response
Acceptance:
- .kogen/intents/kogen-claude-readiness-reject-null-json/acceptance.feature
- features/steps/kogen-claude-readiness-reject-null-json__steps.js
- features/steps/kogen-claude-readiness-reject-null-json__driver/main.go
- features/steps/kogen-claude-readiness-reject-null-json__driver/observe.cjs

Fix `checkClaude` in `cli/readiness/readiness.go` and add unit tests in `cli/readiness/readiness_test.go`. The bug is that `json.Unmarshal(status, &info)` succeeds on JSON `null` and leaves `info` zeroed. No comments, no fallbacks, no options, nothing beyond the outcomes below.

## Decisions
- When `claude auth status --json` outputs JSON `null` (or any non-object JSON value, or trailing tokens after the JSON object), `checkClaude` in `cli/readiness/readiness.go` reports the problem "claude-code: auth status returned invalid JSON" with fix "retry kogen init". (source: request)
- Valid JSON objects from `claude auth status --json` (both signed in with `loggedIn: true` and `authMethod: "claude.ai"`, and not signed in) keep their existing behaviour. (evidence: cli/readiness/readiness.go; cli/readiness/readiness_test.go) (source: request)
- [all repositories] Reusable modules come before extracting a library: reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [kogen] No hard limits on time, size or tries: only soft targets. (source: request)
- No comments, no fallbacks, no options, nothing beyond the requested outcomes. (source: request)
- Acceptance exercises the public readiness.Run and readiness.Text report path used by kogen init, using the existing managed-runtime test seam with no stored token. (decision: D1, round 1) (evidence: cli/readiness.go; cli/readiness/readiness.go; cli/readiness/readiness_test.go) (source: request)

## Source comparison
- Addressed: Request Problem records `go test -run TestReproClaudeAuthNull ./readiness` in `cli/` on `main` (`88d39f61`): `OBSERVED problems=["claude-code: no stored token and no claude.ai subscription sign-in"] fixes=["kogen provider login claude-code"]`. The Null scenario replays that response from a pinned fake runtime.
- Addressed: Wanted 1 is the first Decision and the rejection scenarios in `acceptance.feature`; Wanted 2 is the second Decision and the two valid-object scenarios; Wanted 3 is the null and non-object unit-test requirement under Tests.
- Addressed: the owner Decisions and Not wanted are carried in Decisions. Only `cli/readiness/readiness.go` and `cli/readiness/readiness_test.go` need implementation edits; no protected edits are required. (evidence: .kogen/project.yaml; cli/readiness/readiness.go; cli/readiness/readiness_test.go)
- Omitted: none. Conflicting: none. Superseded: the no-subscription diagnosis for `null` (Request Problem; Null scenario).

## Tests
- Unit tests in `cli/readiness/readiness_test.go` verify that `null` output from `auth status --json` produces "claude-code: auth status returned invalid JSON" with fix "retry kogen init": add a pinned fake runtime case that checks both `checkClaude` results (regression)
- Unit tests in `cli/readiness/readiness_test.go` verify that non-object JSON output from `auth status --json` produces "claude-code: auth status returned invalid JSON" with fix "retry kogen init": cover the remaining non-object types in the same test file (unit)
- Trailing tokens after the JSON object are invalid: cover the rejection and fix in `acceptance.feature` (scenario)
- Valid objects keep their existing behaviour: retain `TestClaudeChecks` in `cli/readiness/readiness_test.go` (evidence: cli/readiness/readiness_test.go) (existing)

## Feasibility
- The public readiness report entry points used by `kogen init` are `readiness.Run` and `readiness.Text`; this acceptance calls both and uses the existing managed-runtime test seam with an isolated home containing no stored token. (evidence: cli/readiness.go; cli/readiness/readiness.go; cli/readiness/readiness_test.go)
- The host has Go 1.27.2 and Node 24.21.0. `TestClaudeChecks` and `TestRunClaudeAuthStatusErrors` passed on the checkout. (probe 1: exit 0, 9.3 s)
- The formatted Go fixture reproduced the null misdiagnosis through the actual report path. Array and trailing-token inputs already produced invalid JSON, and both valid-object outputs matched existing behavior. No provider or live account access was used. (probe 2: exit 0, 6.6 s)
- Generated one correct and six targeted wrong overlays in scratch. (probe 3: exit 0, 0.3 s)
- The final-byte report observer accepted all known-good reports and rejected all known-bad reports, including the right diagnostic with the wrong fix. (probe 4: exit 0, 0.3 s; probe 5: exit 1, 0.1 s)
- The final-byte driver built and exercised a successful local subscription report. (probe 6: exit 0, 4.9 s)
- The correct scratch overlay retained the two existing Claude readiness tests; all wrong patches applied on top of it in check mode. (probe 7: exit 0, 6.9 s)
- evidence: {"id":"local-auth-report-driver","kind":"capability","inputs":["features/steps/kogen-claude-readiness-reject-null-json__driver/main.go"],"observers":[],"checks":[{"name":"support","command":"set -eu; build=$(mktemp -d); trap 'rm -rf \"$build\"' EXIT; driver=\"$PWD/features/steps/kogen-claude-readiness-reject-null-json__driver/main.go\"; (cd cli && go build -o \"$build/report\" \"$driver\"); printf '%s\\n' '{\"loggedIn\":true,\"authMethod\":\"claude.ai\",\"apiProvider\":\"firstParty\"}' | \"$build/report\"","exit":0,"output":"ok models - shape, build, review ready\n"}]}
- evidence: {"id":"models-report-observer","kind":"observer","inputs":[".kogen/intents/kogen-claude-readiness-reject-null-json/report-controls.json"],"observers":["features/steps/kogen-claude-readiness-reject-null-json__driver/observe.cjs"],"checks":[{"name":"good","command":"node -e 'const observe = require(process.argv[1]); const fixtures = require(process.argv[2]); for (const pair of fixtures.good) observe(...pair); console.log(\"accepted all good reports\");' ./features/steps/kogen-claude-readiness-reject-null-json__driver/observe.cjs ./.kogen/intents/kogen-claude-readiness-reject-null-json/report-controls.json","exit":0,"output":"accepted all good reports\n"},{"name":"bad","command":"node -e 'const observe = require(process.argv[1]); const fixtures = require(process.argv[2]); let rejects = 0; for (const pair of fixtures.bad) { try { observe(...pair); } catch (error) { if (error.code !== \"ERR_ASSERTION\") throw error; rejects++; } } if (rejects === fixtures.bad.length) { console.log(\"rejected all bad reports\"); process.exitCode = 1; }' ./features/steps/kogen-claude-readiness-reject-null-json__driver/observe.cjs ./.kogen/intents/kogen-claude-readiness-reject-null-json/report-controls.json","exit":1,"output":"rejected all bad reports\n"}]}
