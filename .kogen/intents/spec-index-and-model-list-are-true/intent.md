# List every spec file and verify every model

Slug: spec-index-and-model-list-are-true
Model: not applicable — the change corrects an index, adds a file-listing check and test runs, and adds no product state
Acceptance:
- .kogen/intents/spec-index-and-model-list-are-true/acceptance.feature
- features/steps/spec-index-and-model-list-are-true__steps.js

The specification index `spec/README.md`, its offline check `spec/check.sh`, the checker `spec/tools/check.mjs` and the models `spec/quint/recovery.qnt` and `spec/quint/stages.qnt` are updated so every feature and model file is listed and verified.

1. `spec/README.md` names every `.feature` file under `spec/features` (including `claude-code-full-lineup.feature` and `executor-wakeup.feature`) and every `.qnt` file under `spec/quint` (`shaping.qnt`, `build.qnt`, `run_control.qnt`, `recovery.qnt`, `stages.qnt`), each with one line describing what it covers. Its out-of-scope sentence no longer excludes providers listed in `docs/providers.md`, so `grep -Fq 'providers beyond' spec/README.md` exits 1.
2. `spec/tools/check.mjs` (`check.mjs`) checks that every `.feature` file in `spec/features` and every `.qnt` file in `spec/quint` is named in `spec/README.md`. When any file is missing, it prints a problem naming that file and exits nonzero. In a temporary copy of `spec/`, `node tools/check.mjs` exits 0 on the clean copy and exits nonzero naming `unlisted-example.feature` when an empty `features/unlisted-example.feature` is added, and naming `unlisted_example.qnt` when an empty `quint/unlisted_example.qnt` is added.
3. `spec/quint/recovery.qnt` and `spec/quint/stages.qnt` each gain at least one `Test` run, so `quint test --match Test` passes on them. In `spec/`, `node_modules/.bin/quint typecheck quint/recovery.qnt && node_modules/.bin/quint test --backend typescript quint/recovery.qnt --match Test --seed 1 --max-samples 50` exits 0 printing passing tests, and so does the same command for `quint/stages.qnt`. Fix a model if a run proves it false; do not weaken `val Safety`.
4. `spec/check.sh` runs `typecheck_test`, `run` against `Safety` with recorded seed, samples and steps, and at least one `refute` non-vacuity check for both `recovery.qnt` and `stages.qnt`, matching the three existing models. `sh check.sh` in `spec/` prints passing typecheck, test, `Safety` simulation and non-vacuity lines for all five models and exits 0. The `Checking it` table in `spec/README.md` records the exact seed, samples and steps for all five models.
5. In a temporary copy of `spec/` where `val Safety` in `quint/recovery.qnt` is replaced with `false`, `sh check.sh` exits nonzero naming `recovery.qnt`; the same in `quint/stages.qnt` exits nonzero naming `stages.qnt`.

No new configured check is added (the existing `suite` check already runs `spec/check.sh`). Product code under `cli/`, existing feature scenarios and existing model invariants are unchanged. Earlier Intents are history and the unit tests stay green. Each check runs offline with the installed `spec/node_modules`, in under a minute on the Build's host.

## Decisions
- Every `.feature` file under `spec/features` and every `.qnt` file under `spec/quint` is named in `spec/README.md` with one line describing what it covers; the `Structure` block lists them. (evidence: spec/README.md) (source: request)
- The out-of-scope sentence drops only the item `providers beyond ChatGPT and SuperGrok`; its other exclusions stay, and it names no individual provider. (evidence: docs/providers.md; spec/README.md) (source: request)
- When any `.feature` or `.qnt` file is missing from `spec/README.md`, `check.mjs` prints a problem naming that file and exits nonzero. A file counts as named only when its whole file name appears: `control.qnt` is not named by `run_control.qnt`. (evidence: spec/tools/check.mjs) (source: request)
- An empty `.feature` file is reported as a problem and does not abort `check.mjs`: today it reads `doc.feature.tags` without a feature and would crash before printing any problem. (evidence: spec/tools/check.mjs) (source: request)
- Fix a model if a run proves it false; do not weaken `val Safety`. Existing model invariants are unchanged. (evidence: spec/quint/recovery.qnt; spec/quint/stages.qnt) (source: request)
- `recovery.qnt` is simulated with seed 11, 100 samples, 30 steps, the bounds the README already states for it. (evidence: spec/README.md) (source: request)
- `stages.qnt` is simulated with seed 13, 500 samples, 30 steps, small bounds that keep the added run time low. (evidence: spec/check.sh) (source: request)
- Each of the two added models gets a `refute` that reaches `s.phase != "landed"`, with the model's seed (11 and 13). (evidence: spec/quint/recovery.qnt; spec/quint/stages.qnt) (source: request)
- No new configured check is added. (source: request)

## Source comparison
- Index mismatches (provider exclusion, missing features and models): addressed by items 1 and 2.
- Unrun `recovery.qnt` and `stages.qnt`: addressed by items 3, 4 and 5.
- The README sentence about `ChatGPT and SuperGrok login and status` is not the out-of-scope sentence and is left as it is.
- Acceptance items 1 to 5 of the request are all covered by `acceptance.feature`; none is omitted or superseded.

## Tests
- `spec/README.md` names every feature and model file: the README check in `spec/tools/check.mjs`, run by `spec/check.sh` in the `suite` check (integration)
- `check.mjs` refuses a feature or model file the README does not name, including an empty feature file: add `TestSpecCheckRefusesAFileTheReadmeDoesNotName` to `cli/spec_check_test.go`, running the real `node tools/check.mjs` in a temporary copy of `spec/` without `node_modules`, with `KOGEN_SPEC_NODE_MODULES` set to the installed `spec/node_modules` (integration)
- `recovery.qnt` and `stages.qnt` behavior: new `Test` runs in each model, run by `typecheck_test` in `spec/check.sh` (unit)
- `check.sh` runs the two added models: extend the expected output order in `TestSpecCheckRunsQuintInParallelAndReportsInOrder` in `cli/spec_check_test.go` with their typecheck, `Safety` run and non-vacuity lines (integration)
- The README no longer excludes offered providers: the changed text of `spec/README.md`, checked by the acceptance scenario (scenario)

## Feasibility
- none
