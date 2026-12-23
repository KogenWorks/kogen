# Use short steps in the step limit test

Slug: step-limit-test-uses-short-steps
Model: not applicable — the change only alters the fixture and the waits of one Go test; no product state changes
Acceptance:
- .kogen/intents/step-limit-test-uses-short-steps/acceptance.feature
- features/steps/step-limit-test-uses-short-steps__steps.js
- features/steps/step-limit-test-uses-short-steps__private-copy/step_fault.go
- features/steps/step-limit-test-uses-short-steps__private-copy/cli_fault.go
- features/steps/step-limit-test-uses-short-steps__private-copy/before_test.go

`TestApproveDeadlineSplitCLI` in `cli/approve_deadline_test.go` proves that approval gives each step its own time limit. Its two steps, `setup-1` and acceptance, each sleep six of the ten seconds that `approveShortBound` in `cli/testmain_test.go` allows, so a busy host pushes one of them over its own limit and the test fails although `kogen` is right.

After this change the fixture passes the limit through many short steps, so the distance between each step and its limit is large. The two command limits of this test and its check on `approved.Elapsed` are removed.

Only `cli/approve_deadline_test.go` changes. Production code, `cli/testmain_test.go`, the number of parallel tests and `test/suite.sh` stay as they are. No test is skipped, repeated on failure or removed.

## Decisions
- The fixture has twelve setup steps and the acceptance step, and each waits with one `sleep 1`: each wait is one tenth of the ten-second limit, and the waits alone add up to 13 seconds (evidence: cli/approve_deadline_test.go; cli/testmain_test.go) (source: request)
- Each setup step records its own number, and the test requires after the card and again after the approval that every setup step and acceptance ran exactly once; both failures keep the words `want once each` (evidence: cli/approve_deadline_test.go) (source: request)
- The test still requires that the whole card took longer than `approveShortBound`, with the failure text that starts `the card took` (evidence: cli/approve_deadline_test.go) (source: request)
- Reuse on the second approval is judged by the run counts alone; the 30-second check on `approved.Elapsed` is removed (source: request)
- This test waits for both of its `kogen` commands to exit; its two-minute and one-minute limits are removed, not raised, and the limit of the Go run stays the guard against a command that never ends (source: request)
- The helpers `run` and `card` keep their limit argument, and `buildApproveCLIShortBound` keeps its name and signature, because other tests use them with their limits; the wait without a limit shares their code instead of copying it (evidence: cli/approve_deadline_test.go; cli/result_test.go) (source: request)
- The helper measures a command with the one expression `time.Since(began)`, as today: the acceptance replaces it to simulate a card that stays within the limit (evidence: cli/approve_deadline_test.go) (source: request)
- A card that exits with an unexpected code is still reported with the output of the command, which names the step timeout (evidence: cli/approve_deadline_test.go) (source: request)
- The comment above the test states the ten-second limit of the test binary, the 120 seconds of the product, and the number and length of the waits (evidence: cli/approve_deadline_test.go; cli/testmain_test.go) (source: request)
- The product limit of 120 seconds for each step and `approveShortBound` of ten seconds are not changed (evidence: cli/testmain_test.go) (source: request)
- Every other assertion stays: the card is shown, no timeout is reported, the full hash approves, HEAD and the index do not change, and one attempt is recorded as passed (evidence: cli/approve_deadline_test.go) (source: request)
- `TestApproveDeadlineHungCLI` is not changed, and both tests keep their names, because the Intent `k-approve-deadline` runs them by name (evidence: .kogen/intents/k-approve-deadline/acceptance.feature) (source: request)

## Source comparison
- Observed failure (`setup-1` timed out after 13.4 s under load): addressed by the first Decision and the scenario that delays `setup-1` by five seconds, in which the version before this change fails.
- One limit shared by all steps: the request saw `setup-9` time out. Which step it is depends on the host, so the acceptance requires a step timeout and not that name.
- Removed readiness: the request has the test remove `.kogen/local/readiness/goose-labels-go.json` between the card and the approval. The private copy removes the same file at the start of the approval that names the hash, which is the same moment for the test and does not depend on how the Build writes it.
- No other file differs: the acceptance checks both limits and the bytes of `test/suite.sh`; the Review judges the rest of the delivered change against the paragraph above that names the one file.

## Tests
- A step delayed by five seconds does not fail the test, and many short waits outlast one limit: update `TestApproveDeadlineSplitCLI` in `cli/approve_deadline_test.go` (regression)
- One limit shared by all steps, or steps that run again on approval, fail the test: update `TestApproveDeadlineSplitCLI` in `cli/approve_deadline_test.go` (integration)
- A blocked step is stopped at its own limit and nothing it started survives: `TestApproveDeadlineHungCLI` in `cli/approve_deadline_test.go` (existing)

## Proof size
The request asks how a Go test behaves when a step is slow or the rule is broken. No existing step can observe that, so one step file runs the test in a private copy of `cli`, compiled once with the race detector. `step_fault.go` and `cli_fault.go` hold the faults, and `before_test.go` holds the test as it was, because the request asks that the same delay makes it fail.

## One-time proofs
- fixed-limits-removed: `! sed -n '/^func TestApproveDeadlineSplitCLI(/,/^}/p' cli/approve_deadline_test.go | grep -nE 'approved\.Elapsed|time\.Minute|[0-9] ?\* ?time\.Second|context\.With'`
- wrong-comment-removed: `! grep -n '6 seconds in the test binary' cli/approve_deadline_test.go`

## Feasibility
- evidence: {"id":"private-copy-observer","kind":"observer","inputs":[],"observers":["features/steps/step-limit-test-uses-short-steps__steps.js"],"checks":[{"name":"good","command":"node features/steps/step-limit-test-uses-short-steps__steps.js --control good","exit":0,"output":"accepted the known-good runs\n"},{"name":"bad","command":"node features/steps/step-limit-test-uses-short-steps__steps.js --control bad","exit":1,"output":"rejected the known-bad runs\n"}]}
