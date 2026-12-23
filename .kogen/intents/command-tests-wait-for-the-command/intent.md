# Make command tests wait for their command

Slug: command-tests-wait-for-the-command
Model: not applicable — the change only alters how two Go test files wait for child processes; no product state changes
Acceptance:
- .kogen/intents/command-tests-wait-for-the-command/acceptance.feature
- features/steps/command-tests-wait-for-the-command__steps.js
- features/steps/command-tests-wait-for-the-command__private-copy/fault.go
- features/steps/command-tests-wait-for-the-command__private-copy/before_test.go

Some Go tests in `cli` start a command and treat the end of a few seconds of wall time as a failure, so a busy host turns correct work into `signal: killed`. After this change a test that runs a command which is expected to finish waits until it finishes, and its verdict comes from the exit status, the output and the files, not from how long it took.

`TestRunCompletionDoesNotOpenPackages` in `cli/facts_test.go` loses its shared five-second `context.WithTimeout`. It observes directly that the named pipe standing in for a package file was opened, says so in its failure and stops the child that opened it. In `cli/login_installed_test.go` the `loginTimeout` limit on the piped login and on the terminal login, and the ten-second deadline on the wait for the terminal to stop echoing, are removed. These three waits end when the login process (`kogen provider login`) reaches the awaited state or exits.

Only those two test files change. Production code (including `cli/facts.go`), test names, the race detector and its settings, the number of parallel tests and `test/suite.sh` do not change. No test is skipped, repeated on failure or removed. No check file of an earlier Intent is edited.

## Decisions
- A test that runs a command which is expected to finish waits until it finishes; its verdict comes from the exit status, the output and the files, not from how long it took (evidence: cli/facts_test.go; cli/login_installed_test.go) (source: request)
- The fixed limits these waits used are removed, not raised and not made configurable; the Go run's own limit in `test/suite.sh` stays the only guard against a command that never ends (evidence: test/suite.sh; cli/facts_test.go; cli/login_installed_test.go) (source: request)
- `TestRunCompletionDoesNotOpenPackages` detects a reader of the package pipe by observing that the pipe was opened, for example with a writer whose blocking open returns only once a reader has opened the pipe, and never infers it from elapsed time (evidence: cli/facts_test.go; cli/facts.go) (source: request)
- When the pipe was opened, the failure contains the text `a package file was opened`, and the test stops that child and waits for its end before it returns, so the child does not outlive the test (evidence: cli/facts_test.go) (source: request)
- Completion for `resume` and `resume-corrected` is still proven to print the one candidate line exactly and to open no package file; another line fails the test and is shown in the failure (evidence: cli/facts_test.go; cli/facts.go) (source: request)
- When the login process exits before the terminal stops echoing, the terminal login test fails with the text `login exited early` and shows its stdout and stderr (evidence: cli/login_installed_test.go) (source: request)
- The login tests keep every assertion: exit codes, saved credentials, restored terminal, no key in the output and no echoed key; the login subtest names and the text `terminal was not restored` stay, because the check of the Intent `kogen-checks-stall-kogen-builds` reads both (evidence: cli/login_installed_test.go) (source: request)
- The tests of `cli/facts_test.go` keep working in a copy of only `cli` and `docs`, as an earlier Intent's check runs them (evidence: cli/facts_test.go) (source: request)
- The children keep inheriting the environment of the test process, and the helpers `factProject`, `loginEnv`, `credentialPath` and `readFileOrNil` keep their names and signatures: the acceptance selects its faults through the environment and compiles the earlier test versions beside the changed ones (evidence: cli/facts_test.go; cli/login_installed_test.go; cli/testmain_test.go) (source: request)

## Source comparison
- Need 1 (wait until the command finishes) and Need 4 (limits removed, not raised, not configurable): addressed by the first two Decisions, the two slow-command scenarios and the one-time proof.
- Need 2 (the package pipe): addressed by the third and fourth Decisions and the scenario for an opened package file, which covers a child of each operation.
- Need 3 (the three login waits): addressed by the login Decisions and the slow-login and early-exit scenarios.
- Acceptance, unmodified tests with the race detector: addressed by the scenario without a fault and by the configured `suite` check, which runs `go test -race` on the checkout itself.
- Acceptance, no other file differs: the scenario without a fault pins the bytes of the files a wrong fix would most plausibly touch; the rest of the delivered change is judged by the Review against the paragraph above that names the two files.
- Paused login: the pause happens only the first time `kogen provider login` runs with each `HOME`, remembered by a marker file there.

## Tests
- A completion child that needs longer than the old limit passes: update `TestRunCompletionDoesNotOpenPackages` in `cli/facts_test.go` (regression)
- Completion that opens a package file is reported as that and its child is stopped: update `TestRunCompletionDoesNotOpenPackages` in `cli/facts_test.go` (integration)
- A different candidate line fails and is shown: `TestRunCompletionDoesNotOpenPackages` in `cli/facts_test.go` (existing)
- A login that needs longer than the old limits passes, piped and on a terminal: update `TestInstalledKeyLoginUnderPipesAndATerminal` in `cli/login_installed_test.go` (regression)
- A login that exits before the terminal stops echoing is reported with its output: update `TestInstalledKeyLoginUnderPipesAndATerminal` in `cli/login_installed_test.go` (integration)

## Proof size
The request asks how two Go tests behave when their commands are slow or wrong. No existing step can observe that, so one step file runs them in a private copy of `cli` and `docs`, compiled once with the race detector. `fault.go` holds the faults and `before_test.go` holds the two tests as they were before the change, because the request asks that the same pauses make that version fail.

## One-time proofs
- fixed-limits-removed: `! grep -nE 'context.With(Timeout|Deadline)|loginTimeout|time.(After|AfterFunc|NewTimer|Now|Second|Minute)' cli/facts_test.go cli/login_installed_test.go`

## Feasibility
- evidence: {"id":"private-copy-observer","kind":"observer","inputs":[],"observers":["features/steps/command-tests-wait-for-the-command__steps.js"],"checks":[{"name":"good","command":"node features/steps/command-tests-wait-for-the-command__steps.js --control good","exit":0,"output":"accepted the known-good runs\n"},{"name":"bad","command":"node features/steps/command-tests-wait-for-the-command__steps.js --control bad","exit":1,"output":"rejected the known-bad runs\n"}]}
