# Await foreground acceptance command outcome

Slug: await-foreground-acceptance-command
Model: not applicable — the change gives one test-harness step registration its own unlimited deadline; it adds no product state, transition or interacting rule
Acceptance:
- .kogen/intents/await-foreground-acceptance-command/acceptance.feature
- features/steps/await-foreground-acceptance-command__steps.js
- features/steps/await-foreground-acceptance-command__driver/main.cjs

A valid long-running foreground CLI command loses its acceptance check when Cucumber's inherited 15-minute step deadline (`setDefaultTimeout(15 * 60 * 1000)` in `test/acceptance/support/world.js`) expires. Example: spec/features/06-reviewing.feature:33 stopped at `the caller runs "kogen intent build is-even"` with "function timed out, ensure the callback is executed within 900000 milliseconds".

After this change, the installed test harness's ordinary foreground step `the caller runs "([^"]*)"` (registered in `test/acceptance/steps/steps.js` from the pattern list of `spec/features/STEPS.md`) awaits the actual command outcome even past the inherited deadline: a late success passes the step and a real rejection fails it with that rejection. Only that one step registration changes. The inherited default, every other step (including `the caller runs "..." in the background`, `... in the folder`, `... with stdin:`), hooks, fixture selection, scenarios and product code stay as they are. Argument handling, error propagation, command supervision, interruption and cleanup stay exactly as the registration's dispatch gives them.

Test infrastructure only. The Build adds test coverage for the changed registration next to the existing standalone acceptance tests in `test/acceptance/` (for example in the style of `large-review-fixture.test.cjs`): it loads the real registration with the command dispatch held pending, runs the step through Cucumber's own step runner under a controlled clock, shows the original timeout as a negative control, then a late success and a real rejection. No real-time wait, no source-text-only assertion, no weakening of the oversized review assertions and no change to scenario selection. Every new asynchronous step and hook (including fixture setup and teardown) gets its own `{timeout: -1}`. No child process or wrapper gets a deadline. The code carries no comments, no fallbacks and no options.

## Decisions
- The ordinary foreground step awaits the actual command outcome even past the inherited deadline: it gets its own `{timeout: -1}` on its registration only, with no deadline anywhere else on its path. (source: request)
- The step's own deadline is the only thing removed; `setDefaultTimeout(15 * 60 * 1000)` and every other registration keep the inherited deadline, so a hung background or other step still fails as before. (evidence: test/acceptance/support/world.js; test/acceptance/steps/steps.js) (source: request)
- No child process or wrapper deadlines: neither the step registration nor the acceptance driver puts a timer or `timeout` option on a child process or on the dispatch promise. (source: request)
- Every new asynchronous step and hook, including fixture setup and teardown, declares its own `{timeout: -1}`. (source: request)
- The Build's coverage and this Intent's driver exercise the real registration by stubbing only the handlers module's `dispatch` with a pending promise, replacing the timer functions of Cucumber's `lib/time` (and the global `setTimeout`/`clearTimeout`) with a controlled clock, and running the matching step definition through Cucumber's `lib/runtime/step_runner`; the late-success and rejection cases advance the clock past 900000 ms and then past 2147483647 ms before settling, so any finite own deadline or wrapper timer also fires. (evidence: test/acceptance/steps/steps.js; test/acceptance/fixed-wait-regression.cjs; features/steps/k_acceptance_fixed_wait_steps.js) (assumption: the installed Cucumber 13.3.0 internals `lib/time`, `lib/runtime/step_runner` and `support_code_library_builder` keep these shapes; observed in node_modules, which is not tracked) (source: request)
- Durable coverage is a standalone Node test under `test/acceptance/` like the existing `.cjs` tests, not a spec/features scenario; the Intent's own acceptance does not depend on any file or test name the Build invents. (evidence: test/acceptance/large-review-fixture.test.cjs; test/acceptance/package.json) (assumption: the maintainers accept a standalone test file whose wiring follows the existing `test/acceptance/*.test.cjs` convention) (source: request)
- Apply no hard limits to acceptance drivers: the driver runs with no timeout of its own. (source: request)
- The ordinary foreground step awaits the actual command outcome even past the inherited deadline: only its registration gets {timeout: -1}. (decision: D1, round 1) (constraint: Only the pattern ^the\ caller\ runs\ "([^"]*)"$ changes) (constraint: default timeout, other steps, hooks, scenarios and product code unchanged) (evidence: test/acceptance/steps/steps.js; test/acceptance/support/world.js) (assumption: Observed only in a scratch copy: a patched registration with {timeout: -1} kept a pending command unsettled across 900000 and 2147483647 ms on a controlled clock; the unpatched one failed at 900000 ms.) (source: request)
- Coverage and driver exercise the real registration by stubbing only handlers.dispatch with a pending promise, replacing Cucumber lib/time timers and global timers with a controlled clock, and running the definition through lib/runtime/step_runner. (decision: D2, round 1) (constraint: No real-time wait) (constraint: no source-text-only assertion) (constraint: no child process or wrapper deadlines) (evidence: test/acceptance/steps/steps.js; test/acceptance/fixed-wait-regression.cjs; features/steps/k_acceptance_fixed_wait_steps.js) (assumption: Depends on installed Cucumber 13.3.0 internals in test/acceptance/node_modules (untracked); observed working in a scratch run, not retained by Kogen.) (source: request)

## Source comparison
- Addressed: the 900000 ms timeout of attempt f392a12e for b7576198 at spec/features/06-reviewing.feature:33; the control run and the foreground run in scenario 1 reproduce it under a controlled clock, with the control showing the original timeout message and the foreground step staying pending.
- Addressed: "awaits the actual command outcome even past the inherited deadline": scenario 1 (late success after 900000 ms and after 2147483647 ms) and scenario 2 (real rejection after the same advances).
- Addressed: "Preserve argument handling, error propagation": scenario 1 checks the dispatch receives the step world, exactly the captured command and no attachment; scenario 2 checks the rejection message reaches the failed step.
- Addressed: "Leave defaults, unrelated steps ... alone": scenario 1 runs the `in the background` registration, which must still fail at 900000 ms with the inherited message.
- Addressed: "Exercise the real registration with a pending command under a controlled clock ... negative control ... late success ... real rejection": both scenarios and the Build's own coverage.
- Addressed: "No child process or wrapper deadlines": the controlled clock also replaces the global timer, so a wrapper timer fires and fails the pending check.
- Omitted: the Linux MacBook attempt and Build ids as executable inputs; the original product result after the timeout is unknown, as the evidence states.
- Omitted as out of scope: the other `the caller runs` variants and spec/features, hooks, fixture selection and product code (request: leave alone).

## Tests
- The foreground step stays pending past the inherited 900000 ms deadline and passes on late success, with its captured command as the only argument: scenario 1 of acceptance.feature and the Build's standalone test (regression)
- A real command rejection after the inherited deadline fails the foreground step with that rejection: scenario 2 of acceptance.feature and the Build's standalone test (regression)
- The original timeout is demonstrated as a negative control and unrelated steps keep the inherited deadline: scenario 1 of acceptance.feature and the Build's standalone test (regression)

## Feasibility
- none
