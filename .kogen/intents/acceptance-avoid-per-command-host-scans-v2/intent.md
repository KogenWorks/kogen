# Stop per-command host scans in acceptance

Slug: acceptance-avoid-per-command-host-scans-v2
Model: not applicable — the change removes a recurring timer from the acceptance test harness; it adds no product state, transition or interacting rule
Acceptance:
- .kogen/intents/acceptance-avoid-per-command-host-scans-v2/acceptance.feature
- features/steps/acceptance-avoid-per-command-host-scans-v2__steps.js
- features/steps/acceptance-avoid-per-command-host-scans-v2__driver/main.cjs

The acceptance world (`test/acceptance/support/world.js:580-619`) starts a 100 ms timer (`startSupervisedGroupTracking`) for every active Kogen command; each tick synchronously runs `/bin/ps -axo pid=,ppid=,pgid=,command=` over the whole host, even when `observeProcessArguments` is false.

After this change no recurring `/bin/ps` scan runs per active command. `startSupervisedGroupTracking`, `stopSupervisedGroupTracking` and the `groupTracker` timer are removed completely, with their call sites in `invoke`. The existing one-shot scan `trackSupervisedGroups` stays and runs on demand: in `sendSignal` before a signal is sent to a Kogen command (existing `trackKogenGroups` calls in `test/acceptance/support/handlers.js` stay), and once in `cleanup` for every Kogen command still running, before any process is killed. Teardown still kills each recorded supervised group (`commandGroups`) and each command group (`kogenGroups`).

Scenarios that enable process argument observation (`observeProcessArguments` true, set in `test/acceptance/support/hooks.js`) behave exactly as before: their `startProcessTreeMonitor` polling, `pollProcessTree` and recorded process arguments are unchanged. Product code, other harness code, scenario selection and `.kogen/project.yaml` stay as they are. The code carries no comments, no fallbacks and no options.

The acceptance feature drives the real `AcceptanceWorld` through a driver that counts every `ps` invocation made through `child_process`, runs a fake Kogen command that leaves a detached process group whose command line contains `__kogen_supervise`, and tears the world down. The Build adds a durable standalone `node --test` file next to the existing `test/acceptance/*.test.cjs` tests that checks the same two outcomes (no recurring `/bin/ps` polling with observation off; the supervised group stopped by teardown).

## Decisions
- Remove the per-command recurring group tracker completely (`startSupervisedGroupTracking`, `stopSupervisedGroupTracking`, `groupTracker`, their two call sites in `invoke`); keep no replacement timer, option or fallback. (constraint: with observeProcessArguments false no recurring /bin/ps scan runs per active command) (evidence: test/acceptance/support/world.js) (source: request)
- Argument-observation scenarios are untouched: `startProcessTreeMonitor`, `pollProcessTree`, `listHostProcesses` and the `observeProcessArguments` selection in hooks stay as they are. (constraint: scenarios that enable observeProcessArguments keep working unchanged) (evidence: test/acceptance/support/world.js; test/acceptance/support/hooks.js) (source: request)
- "Recurring" means more than one: the acceptance allows at most 1 ps listing during a 1500 ms active window of a Kogen command with observation off; the removed tracker made one listing at spawn and one every 100 ms. The correct implementation makes none. (evidence: test/acceptance/support/world.js) (assumption: a single non-recurring listing is acceptable to the requester; the request forbids only recurring scans) (source: request)
- The durable test is a standalone `node --test` file under `test/acceptance/` in the style of the existing `.test.cjs` files; the Intent's own acceptance does not depend on any file or test name the Build invents. (evidence: test/acceptance/foreground-timeout.test.cjs; test/acceptance/package.json) (assumption: like the existing `.test.cjs` files it is not wired into the configured checks, whose `suite` check runs the cucumber scenarios of spec/features only) (source: request)
- Supervised process-group cleanup (`commandGroups` / `kogenGroups`) still stops spawned Kogen commands and their supervised descendant groups on teardown without leaving stray processes. (decision: D6, round 2) (constraint: teardown still kills commandGroups and kogenGroups) (evidence: test/acceptance/support/world.js; test/acceptance/support/handlers.js)  (revises: D2 because the earlier decision stated the scan mechanism instead of the request's guarantee) (assumption: no existing scenario depended on a group being recorded only by the removed 100 ms tracker; the full acceptance run is the evidence) (source: request)
- Remove the per-command recurring group tracker completely (startSupervisedGroupTracking, stopSupervisedGroupTracking, groupTracker, their two call sites in invoke); keep no replacement timer, option or fallback. (decision: D1, round 1) (constraint: with observeProcessArguments false no recurring /bin/ps scan runs per active command) (evidence: test/acceptance/support/world.js) (assumption: Observed only in a scratch copy: with the tracker removed the fake-command driver counted zero ps listings; the unmodified world counted 16 in 1.5 s.) (source: request)
- Supervised group discovery stays a one-shot trackSupervisedGroups scan run on demand: before sendSignal signals a Kogen command and once in cleanup for Kogen commands still running, before any kill; existing trackKogenGroups calls in handlers are untouched. (decision: D2, round 1) (constraint: teardown still kills commandGroups and kogenGroups so no spawned command or supervised descendant group is left running) (evidence: test/acceptance/support/world.js; test/acceptance/support/handlers.js) (assumption: No existing scenario is known to depend on a group being recorded only by the removed 100 ms tracker between those moments; the full acceptance run is the evidence.) (source: request)
- Argument-observation scenarios are untouched: startProcessTreeMonitor, pollProcessTree, listHostProcesses and the observeProcessArguments selection in hooks stay as they are. (decision: D3, round 1) (constraint: scenarios that enable observeProcessArguments keep working unchanged) (evidence: test/acceptance/support/world.js; test/acceptance/support/hooks.js) (source: request)
- Recurring means more than one: acceptance allows at most 1 ps listing during a 1500 ms active window of a Kogen command with observation off; the correct implementation makes none. (decision: D4, round 1) (evidence: test/acceptance/support/world.js) (assumption: A single non-recurring listing is assumed acceptable to the requester.) (source: request)
- The durable test is a standalone node --test file under test/acceptance/ in the style of existing .test.cjs files; the Intent's own acceptance does not depend on any file or test name the Build invents. (decision: D5, round 1) (evidence: test/acceptance/foreground-timeout.test.cjs; test/acceptance/package.json) (assumption: Like the existing .test.cjs files it is not wired into the configured checks, whose suite check runs the cucumber scenarios of spec/features only.) (source: request)

## Source comparison
- Addressed: the problem location `test/acceptance/support/world.js:580-619`: the recurring tracker there is removed (scenario 1 counts every `ps` invocation).
- Addressed: want 1 (no recurring ps scans per active command with observation off): scenario 1, counting every `ps` invocation made through `child_process` during the active window.
- Addressed: want 2 (supervised group cleanup on teardown): scenario 1 checks the detached `__kogen_supervise` group runs before teardown and no process of it runs after; scenario 2 checks the same with observation on.
- Addressed: want 3 (observation scenarios unchanged): scenario 2 checks the observed process arguments still include the supervised descendant's `__kogen_supervise` command line.
- Addressed: want 4 (automated tests in test/acceptance): the Build's standalone test plus this Intent's driver-based acceptance.
- Addressed: want 5 (every configured check passes): the suite check runs the full acceptance scenarios against the changed world.
- Omitted as historical evidence, not executable input: prior item `0dcd2e54` (`acceptance-avoid-per-command-host-scans`) failed attempt 1 (`0ace9986`) in Shape with `candidate/executor_round_limit: the executor used its 6 rounds without a verified, reviewed candidate` and attempt 2 (`70d668ed`) in Build with `3832 steps (3822 passed, 8 skipped, 2 failed)`, before `9ac26155` lowered workers on small hosts.
- Omitted as out of scope: product code, `.kogen/project.yaml` and worker selection.

## Tests
- No recurring ps polling per active command with observation off: scenario 1 of acceptance.feature and the Build's standalone test (regression)
- Supervised and command groups are stopped by teardown: scenario 1 of acceptance.feature and the Build's standalone test (regression)
- Argument observation stays unchanged: scenario 2 of acceptance.feature (regression)
- Kept harness behavior for all other scenarios: the existing spec/features scenarios run by the `suite` check (existing)

## Feasibility
- none
