# Normalize CRLF in stage results

Slug: kogen-stage-result-strip-crlf
Model: not applicable — line-ending normalization adds no state or transition.
Acceptance:
- .kogen/intents/kogen-stage-result-strip-crlf/acceptance.feature
- features/steps/kogen-stage-result-strip-crlf__steps.js
- features/steps/kogen-stage-result-strip-crlf__driver/observe_test.go

In `cli/result.go`, `noteLine` strips a trailing `\r` before matching or recording `last`, `next`, `card`, `buildID`, and `stopped`. CRLF output then populates `card_sha256`, `build_id`, `commit`, `next`, and `line` in `.kogen/local/results/<slug>/<stage>.json` exactly as LF output does, with no trailing `\r` in those values. Existing LF-terminated output and output without a final line ending keep their behavior. Only stage-result interpretation changes, not command stdout. No comments, no fallbacks, no options, nothing beyond the requested outcomes.

## Decisions
- Strip only the trailing carriage return at line interpretation; preserve the existing matching, field selection, run commit lookup, and JSON format (evidence: cli/result.go) (source: request)
- "[all repositories] Reusable modules come before extracting a library": Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- "[all repositories] No AGENTS.md or GEMINI.md files": No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- "[kogen] No hard limits on time, size or tries": No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)
- Shaper choice, acceptance only: `KOGEN_CRLF_FIXTURE` and `KOGEN_CRLF_RESULTS` pass fixture data and an observation path to the owned `TestAcceptanceStageResultLineEndings` observer through the scratch overlay target `zz_acceptance_stage_result_line_endings_test.go`. These are not product options or names that the Build must supply; acceptance asserts the persisted result fields (assumption: The requested coverage does not establish this specific acceptance observer wiring; neither repository evidence nor a recorded assumption supports it.) (source: request)

## Source comparison
- Addressed: Wanted 1 maps to the outcome and the `landed`, `failed`, `stopped`, and general failure rows in acceptance. The request's `goose-labels-go` and `Next: kogen intent build goose-labels-go` are executable inputs; the historical missing fields and trailing carriage return are the old failure, not expected output. The scenario supplies a local Build run record so the existing commit lookup can return an exact value.
- Addressed: Wanted 2 maps to the same acceptance expectations for LF and an unterminated final line. The existing outcome selection and omission of fields with no value are preserved.
- Addressed: Wanted 3 maps to the CRLF unit regression in Tests, with a separate acceptance assertion of the persisted JSON. The three supplied decisions and the Not wanted exclusions remain in Decisions. No requested behavior or settled literal is omitted or superseded.

## Tests
- CRLF `landed`, `failed`, `stopped`, `Next:`, and `SHA-256:` output produces exact `build_id`, `commit`, `card_sha256`, `next`, and `line` fields without trailing carriage returns: add unit regression coverage in `cli/result_test.go` that fails on the unfixed parser (unit)
- CRLF produces the same persisted Build results as LF while plain LF and an unterminated final line retain their behavior: exercise the stdout-to-JSON boundary in `Record exact fields regardless of line ending`, including the general failure diagnostic and the preferred failed or stopped diagnostic (integration)

## Feasibility
- The existing stage result tests passed in the local Go 1.27.2 module, with the unterminated Build summary and ordinary approval output as baselines (evidence: cli/result_test.go; cli/go.mod; ran `cd cli && go test -count=1 -run '^TestIntentBuildResultAttempt$' .`; ran `cd cli && go test -count=1 -run '^TestIntentStageResultFiles$' .`).
- Acceptance uses the configured Node/Cucumber route and the local Go 1.27.2 module with its pinned dependencies available. The listed Go fixture is injected via `go test -overlay` and calls the existing `withResult` and `seenWriter` entry points with temporary projects; no model, account or Git history is needed. It reads the resulting `build.json` files, not test-runner summary text (evidence: .kogen/project.yaml; cli/go.mod; cli/result.go).
- evidence: {"id":"stage-result-observer","kind":"observer","inputs":["features/steps/kogen-stage-result-strip-crlf__steps.js","features/steps/kogen-stage-result-strip-crlf__driver/observe_test.go"],"observers":["features/steps/kogen-stage-result-strip-crlf__steps.js","features/steps/kogen-stage-result-strip-crlf__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-stage-result-strip-crlf__steps.js good","exit":0,"output":"accepted known-good stage results\n"},{"name":"bad","command":"node features/steps/kogen-stage-result-strip-crlf__steps.js bad","exit":1,"output":"rejected a corrupt value for each observed field\n"}]}
