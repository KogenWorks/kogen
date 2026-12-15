# Reject non-object retained custody lines

Slug: kogen-recheck-reject-null-custody-line
Model: not applicable — this changes per-line input validation, not session state or transitions.
Acceptance:
- .kogen/intents/kogen-recheck-reject-null-custody-line/acceptance.feature
- features/steps/kogen-recheck-reject-null-custody-line__steps.js
- features/steps/kogen-recheck-reject-null-custody-line__driver/hash.go

`kogen intent recheck <slug> [<gate>] [--project DIR]` reads `.kogen/local/shaping/<slug>/events.ndjson`. In `cli/recheck.go`, reject any line whose trimmed JSON value is not a JSON object with `intent/recheck_unavailable`, detail `unreadable retained custody`, and process exit code 3. This replaces silent acceptance of `null` as an empty event. Keep the existing behavior for valid NDJSON object lines and leave the rest of recheck unchanged. Add regression unit tests in `cli/recheck_test.go`.

## Decisions
- `recheck` in `cli/recheck.go` rejects any line in `events.ndjson` whose trimmed JSON value is not a JSON object (including `null` and blank lines) with `intent/recheck_unavailable` and detail `unreadable retained custody` (exit code 3). Each line must contain one complete object; surrounding JSON whitespace does not invalidate an object. (source: request)
- When a line is rejected, retain the existing `gate` line and report unreadable custody rather than a downstream gate diagnostic. Keep the preconditions and handling of file-open, actual I/O and incomplete-session failures unchanged. (evidence: cli/recheck.go; cli/third_party/kogen-loop/sys/error.go) (source: request)
- Valid NDJSON object lines keep their existing `recheck` behaviour, including objects without an event name. A line terminator ends the preceding line and does not by itself add a blank line. Do not add event schema checks or change session selection, custody matching, or either gate. (evidence: cli/recheck.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- Do not add `AGENTS.md` or `GEMINI.md` files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. A commit that shows Unverified or a test identity is removed from main at once. Refines dec-never-disable-commit-signing-20261008. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- Apply the same object validation to every line without a fixed line-size ceiling in this custody reader. The former scanner ceiling must not prevent validation or normal handling of a valid object. This does not change limits elsewhere in Kogen. (evidence: cli/recheck.go) (source: request)

## Source comparison
- Addressed: Wanted 1 maps to the per-line rule and rejection scenarios, including both forms of blank input and valid non-object JSON. Wanted 2 maps to the object-only scenarios, including whitespace and an object without an event name. Other existing behavior and its tests are not replaced.
- Addressed: Wanted 3 maps to the regression in `cli/recheck_test.go` in Tests and the two null-placement CLI scenarios. The first scenario carries the supplied reproduction (`main` at `88d39f61`, `go test -v -run TestReproRecheckNullCustodyLine .` in `cli/`) through the actual CLI with matching `static_checks` and `session_end` custody. The historical test command is evidence, not an acceptance prerequisite.
- Superseded: the Problem's successful decoding of `null` into an empty event by `json.Unmarshal(scan.Bytes(), &e)` is replaced by the unreadable-custody error. The old model-free diagnostic remains the correct result for the valid fixture. To meet Wanted 1 and the no-hard-limits decision together, the scanner ceiling in this reader no longer preempts object validation; the large-line scenarios check rejection and normal handling respectively. Not wanted and the four owner decisions carry through in Decisions. No protected implementation edit or dependency change is required.

## Tests
- Per-line object requirement and exact CLI diagnostic and status: rejection scenarios in `acceptance.feature` through a locally built CLI and retained file in a temporary Git repository (scenario)
- Null before or between retained events must be reported as unreadable custody: add unit regression coverage calling `recheck` in `cli/recheck_test.go` with current local custody and checking the returned error's class, reason, detail and exit code (regression)
- Object-only custody reaches existing gate behavior: Retain the diagnostic for object-only custody in `acceptance.feature` (scenario)
- No fixed custody line-size ceiling: the two scenarios for lines larger than the former scanner capacity in `acceptance.feature` (scenario)
- Checkout-local custody checks remain unchanged: `TestRecheckCustodyDoesNotFollowOtherRecord` in `cli/recheck_test.go` (existing)

## Feasibility
- Go 1.27.2, Node 24.21.0, Git 2.53.0 and configured Cucumber 13.3.0 were available. The tool and checkout-local custody test probes exited 0 (0.0 s and 22.1 s, respectively); the Cucumber and dependency inspection exited 0 (0.4 s). The local fixture builds the current CLI from `cli/` and builds the hash helper against the same pinned Go modules with network resolution disabled. It uses an isolated no-checkout clone of the acceptance snapshot, reusing an existing commit without authoring or signing a fixture commit. It does not sign in or run a model.
- The unchanged-tree CLI probe (exit 1, 46.1 s) of two scenarios passed object-only custody and failed at the expected null assertion with exit 3 and the old model-free detail, not at setup. A focused configured Cucumber run on the initial scratch validation overlay passed the padded-null, whitespace-only and JSON string cases (exit 0, 40.6 s).
- The two large-line scenarios on the unchanged tree both reached the CLI and reported incomplete custody (exit 1, 22.5 s). On the final scratch correct overlay they both passed; the overlay was formatted and all wrong patches applied against it in `git apply --check` (exit 0, 21.6 s).
- The coordinator and verification source inspection confirmed that clean acceptance materializes a repository with HEAD (exit 0, under 0.1 s). The final clone fixture from a detached checkout passed object-only custody and reproduced the ordinary null mismatch (exit 1, 26.8 s). The final observer control probe confirmed JavaScript syntax and recorded the two outcomes below (exit 0, 0.1 s). The negative control checks that sharing exit code 3 is not enough to pass.
- evidence: {"id":"recheck-custody-observer","kind":"observer","inputs":["features/steps/kogen-recheck-reject-null-custody-line__steps.js"],"observers":["features/steps/kogen-recheck-reject-null-custody-line__steps.js"],"checks":[{"name":"good","command":"node features/steps/kogen-recheck-reject-null-custody-line__steps.js good","exit":0,"output":"accepted the unreadable-custody diagnostic\n"},{"name":"bad","command":"node features/steps/kogen-recheck-reject-null-custody-line__steps.js bad","exit":1,"output":"rejected the model-free diagnostic in place of unreadable custody\n"}]}
