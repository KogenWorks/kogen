# Accept kogen-setup fbb2212d in tests and spec

Slug: release-held-kogen-setup-fbb2212d
Model: not applicable — this change updates tests and living-spec prose for kogen-setup compatibility without introducing stateful behavior.
Acceptance:
- .kogen/intents/release-held-kogen-setup-fbb2212d/acceptance.feature
- features/steps/release-held-kogen-setup-fbb2212d__setup_compat.js

Update the repository's tests and living specification so that tests pass with both the pinned `kogen-setup` (`1399ec9f`) and `kogen-setup` `fbb2212d` (which includes `64aa57af`, refusing setup without an acceptance runner). Do not modify `cli/go.mod`, `cli/go.sum`, or any other protected file; the release moves the pin separately once these tests accept it.

Required file changes:
- `cli/consumes/kogen-setup/helper_test.go`: in `newInitFx`, update the fake `node` program so it first tests `[ "$1" = --version ]` and runs `echo v24.0.0` (exiting 0), while keeping its existing `$KOGEN_ACCEPTANCE_REPORT` behavior.
- `spec/features/01-project-setup.feature`, scenario "An existing runner that does not start is reported and acceptance stays unset": replace the three `Then`/`And` lines after `When the caller runs "kogen init"` with the single line `Then stdout matches "(Acceptance: not configured: |environment/acceptance_unavailable: .*)the runner check failed with status 1"`.
- `spec/features/01-project-setup.feature`, scenario "In a repository without commits, init makes the first commit": replace the exact `stdout is:` block with individual `And stdout contains` steps for each required line ("Initialized Kogen in {abs:.}", "Commit: {sha8} Initial commit (the first commit of this repository)", "Next: add the project's checks to commands.checks in", "ok install - {installed_version}; node, cucumber and quint run", "ok git - repository {abs:.}", "ok config - ", "project.yaml is valid", "fail models - shape: chatgpt has no stored login; build: chatgpt has no stored login; review: chatgpt has no stored login", "fix: kogen provider login chatgpt"), keeping the commit message step.
- `test/acceptance/support/handlers.js`, step "the project has the Kogen configuration and ignore line written but not committed": write `.kogen/project.yaml` with an acceptance runner (`run: 'true'` as a YAML string and `steps_dir: features/steps`) in place of the template's two `null` values, without changing `initTemplate()`.
- `spec/prose/01-project-setup.md`: update every place that disagrees with `fbb2212d`:
  - SET-13: when the runner check fails, or Kogen's Node or Cucumber is unavailable, `init` refuses with `environment/acceptance_unavailable`, naming the reason, and commits no configuration.
  - SET-2 output: `not configured: <reason>` is no longer a form of `<how>`, and the `Next:` line about `commands.acceptance` applies to a committed configuration without an acceptance command.
  - SET-2 empty repository: `init` writes the template with the verified Cucumber bridge and prints only the `Next:` line about `commands.checks`.
  - SET-3: a leftover uncommitted configuration is committed only when it has an acceptance runner; otherwise `init` refuses with `environment/acceptance_unavailable`.

## Decisions
- Keep cli/go.mod, cli/go.sum, and all other protected files unchanged, limiting edits to the four named test and living-spec files. (decision: D1, round 1) (evidence: cli/consumes/kogen-setup/helper_test.go; spec/features/01-project-setup.feature; test/acceptance/support/handlers.js; spec/prose/01-project-setup.md) (source: request)
- Write run: 'true' as a quoted YAML string alongside steps_dir: features/steps in the uncommitted-configuration step of test/acceptance/support/handlers.js while leaving initTemplate() unchanged. (decision: D2, round 1) (evidence: test/acceptance/support/handlers.js) (source: request)

## Source comparison
- Protected files unchanged (`cli/go.mod`, `cli/go.sum`, and all other protected files): addressed in Intent prose and D1.
- Fake `node` program in `cli/consumes/kogen-setup/helper_test.go` (`[ "$1" = --version ]`, `echo v24.0.0`, keeping existing report behavior) and check `grep -qF 'echo v24.0.0' cli/consumes/kogen-setup/helper_test.go`: addressed in Intent prose and acceptance scenario 1.
- `spec/features/01-project-setup.feature` runner-check failure scenario and check `! grep -qF 'stdout contains "Acceptance: not configured: the runner check failed with status 1"' spec/features/01-project-setup.feature`: addressed in Intent prose and acceptance scenario 2.
- `spec/features/01-project-setup.feature` empty-repository scenario `stdout contains` steps and preserved commit message step: addressed in Intent prose and acceptance scenario 2.
- `test/acceptance/support/handlers.js` uncommitted configuration step writing acceptance runner (`run` = `true`, `steps_dir` = `features/steps`) without changing `initTemplate()`: addressed in Intent prose, D2, and acceptance scenario 3.
- `spec/prose/01-project-setup.md` updates for SET-13, SET-2 output, SET-2 empty repository, and SET-3, and check `grep -qF 'environment/acceptance_unavailable' spec/prose/01-project-setup.md`: addressed in Intent prose and acceptance scenario 4.

## Tests
- Fake node program prints v24.0.0 on --version and preserves report writing: Go tests in `cli/consumes/kogen-setup` and acceptance scenario 1 (integration)
- Runner-check failure and empty-repo init scenarios accept both pinned and fbb2212d kogen-setup: `spec/features/01-project-setup.feature` via `test/suite.sh` and acceptance scenario 2 (scenario)
- Uncommitted configuration helper supplies an acceptance runner while keeping initTemplate unchanged: `test/acceptance/support/handlers.js` via `test/suite.sh` and acceptance scenario 3 (scenario)
- Living spec `spec/prose/01-project-setup.md` matches fbb2212d across SET-2, SET-3, and SET-13: `spec/check.sh` and acceptance scenario 4 (scenario)

## Feasibility
- none
