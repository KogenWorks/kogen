# Select acceptance workers for small hosts

Slug: select-acceptance-workers-for-small-hosts
Model: not applicable — the change is one fixed command-line selection with no state to model.
Acceptance:
- .kogen/intents/select-acceptance-workers-for-small-hosts/acceptance.feature
- features/steps/select-acceptance-workers-for-small-hosts__steps.js
- features/steps/select-acceptance-workers-for-small-hosts__driver/run.cjs

The `npm test` script of test/acceptance always starts eight Cucumber workers. On a host with at most two available CPUs it must start one worker, and on a host with more it keeps eight. The count is derived from Node's `os.availableParallelism()`. Only the worker selection inside `scripts.test` of test/acceptance/package.json changes, and the eight-worker wording of test/acceptance/README.md is updated. The release, the CLI behavior, process tracking, the worker model choices, the coordinator hooks, the OAuth serial assignment, concurrency within scenarios and all configured checks stay as they are. There is no worker override, no comment and no fallback. Every async acceptance step and hook keeps `{timeout: -1}` and no child process gets a deadline.

## Decisions
- `--parallel` is computed inside `scripts.test` from `os.availableParallelism()`: one when at most two CPUs are available, eight otherwise. The rest of the script (`--strict`, `--tags "not @live"`, both `--require` globs, `--format progress`, the feature path) is unchanged. (constraint: no environment variable, option or override selects the count) (evidence: test/acceptance/package.json) (source: request)
- The README sentence that says Cucumber runs eight workers states one worker at most two CPUs and eight otherwise; its other statements about coordinator hooks and the OAuth serial assignment stay. (evidence: test/acceptance/README.md) (source: request)
- Shaper choice for the acceptance fixture code only (not for the product): the acceptance runs the real `npm test` script in tiny temporary fixtures that copy only that script, with Node's `os.availableParallelism()` replaced by a fixed value through a preloaded module, and observes the effective count in a fixture step through the environment variable `CUCUMBER_TOTAL_WORKERS`, which Cucumber sets for its workers. No full nested suite runs. (evidence: test/acceptance/package.json; features/steps/acceptance-preserve-selected-erlang__steps.js) (assumption: Cucumber 13.3.0, the version pinned in package.json, sets CUCUMBER_TOTAL_WORKERS for its workers, observed in a scratch run) (source: request)
- In Cucumber 13 `--strict` is the default and only `--no-strict` changes behavior, so strict selection is observed with a step that returns pending: the run must exit 1. @live exclusion, JSON formatter forwarding through `npm test -- --format json:<file>` and a deliberately failing step exiting with status 1 are observed in the same fixtures. (evidence: test/acceptance/package.json) (assumption: the pending-step observation on Cucumber 13.3.0 distinguishes --strict from --no-strict, observed in a scratch run) (source: request)
- The new async steps carry `{timeout: -1}`; the helper sets no child deadline and no hook is added; the other acceptance steps and hooks are not touched. (evidence: test/acceptance/steps/steps.js) (source: request)
- Worker count derived inside scripts.test from os.availableParallelism(): one when at most two, eight otherwise (decision: D1, round 1) (constraint: no env var, option or override) (evidence: test/acceptance/package.json) (assumption: none) (source: request)
- Acceptance runs the real npm test script in tiny fixtures with availableParallelism stubbed by a preloaded module and observes CUCUMBER_TOTAL_WORKERS (decision: D2, round 1) (evidence: test/acceptance/package.json; features/steps/acceptance-preserve-selected-erlang__steps.js) (assumption: Observed in scratch runs only (1,1,8 workers for 1,2,4 CPUs; pending step exits 1 under --strict and 0 under --no-strict) on Cucumber 13.3.0; Kogen's readiness will confirm.) (source: request)
- Worker count derived inside scripts.test from os.availableParallelism(): one when at most two, eight otherwise (decision: D3, round 1) (constraint: no environment variable, option or override selects the count) (evidence: test/acceptance/package.json) (assumption: none) (source: request)
- README worker sentence states one worker at most two CPUs and eight otherwise; other statements stay (decision: D4, round 1) (evidence: test/acceptance/README.md) (assumption: none) (source: request)
- Acceptance runs the real npm test script in tiny fixtures with availableParallelism stubbed by a preloaded module and observes the worker total via CUCUMBER_TOTAL_WORKERS (Shaper choice for fixture code) (decision: D5, round 1) (evidence: test/acceptance/package.json; features/steps/acceptance-preserve-selected-erlang__steps.js) (assumption: Observed in scratch runs only on Cucumber 13.3.0 (1,1,8 workers for 1,2,4 CPUs).) (source: request)
- Strict selection observed with a pending step; @live exclusion, JSON forwarding and failure status observed in the same fixtures (decision: D6, round 1) (evidence: test/acceptance/package.json) (assumption: Pending step exits 1 under --strict and 0 under --no-strict in a scratch run on Cucumber 13.3.0.) (source: request)
- New async steps carry {timeout: -1}; no child deadline, no new hook (decision: D7, round 1) (evidence: test/acceptance/steps/steps.js) (assumption: none) (source: request)

## Source comparison
- Addressed: one worker for at most two CPUs and eight otherwise, derived from os.availableParallelism(); scenarios for 1, 2 and 4 CPUs through the real npm test command.
- Addressed: README wording; one scenario checks the new sentence and that the hook and OAuth statements remain.
- Addressed: strict selection, @live exclusion, JSON formatter forwarding and a failing step exiting with status 1, each in its own scenario with tiny local fixtures.
- Addressed: only the worker selection changes; one scenario compares every other package.json field and the rest of the script to the existing text and checks that no environment variable is read.
- Addressed: no positive deadline in the acceptance steps and support files; one scenario scans them.
- Omitted by request: release, CLI behavior, process tracking, worker model choices, any worker override, comments and fallbacks. The coordinator hooks, OAuth serial assignment, concurrency within scenarios and configured checks are untouched and run as the project's existing checks.
- Not measured here: speed on larger hosts, as the request states.

## Tests
- One worker at 1 and 2 available CPUs and eight at 4: three scenarios of acceptance.feature through the real npm test script in a tiny fixture (scenario)
- Strict selection, @live exclusion, JSON formatter forwarding and failure status 1 reaching the caller: one scenario each in the same feature (scenario)
- Only the worker selection of scripts.test changes and the README wording is updated: static scenarios in the same feature (regression)
- No positive deadline in acceptance steps and support: one scenario in the same feature (regression)
- Coordinator hooks, OAuth serial assignment, concurrency within scenarios and all configured checks: the project's existing suite and checks, unchanged (existing)

## Feasibility
- The helper spawns `npm test` in a temporary copy of the layout with the script under test, and needs `npm` on PATH and the installed test/acceptance/node_modules. A scratch run showed 1, 1 and 8 workers for 1, 2 and 4 CPUs and exit status 1 for the pending and failing fixtures.
- evidence: {"id":"workers","kind":"observer","inputs":[".kogen/intents/select-acceptance-workers-for-small-hosts/acceptance.feature"],"observers":["features/steps/select-acceptance-workers-for-small-hosts__steps.js","features/steps/select-acceptance-workers-for-small-hosts__driver/run.cjs"],"checks":[{"name":"good","command":"node features/steps/select-acceptance-workers-for-small-hosts__steps.js good 1 1","exit":0,"output":""},{"name":"bad","command":"node features/steps/select-acceptance-workers-for-small-hosts__steps.js bad 1 1","exit":1,"output":"observation rejected\n"}]}
