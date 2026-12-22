# State the acceptance time limit in the spec

Slug: spec-states-acceptance-time-limit
Model: not applicable — documentation wording only; no state or behavior changes
Acceptance:
- .kogen/intents/spec-states-acceptance-time-limit/acceptance.feature
- features/steps/spec-states-acceptance-time-limit__steps.js

The specification says the acceptance command has no time limit, but the pinned components limit it. Correct three places under `spec/` so that they describe the behavior the pinned components already have. This is documentation only: no Go code, component pin or behavior changes.

The existing behavior to describe: the acceptance run of a Build's verification is stopped after 30 minutes unless `commands.acceptance.timeout` in `.kogen/project.yaml` says otherwise. The value is `none` or a positive whole number with unit `s`, `m` or `h`; another value is refused with `commands.acceptance.timeout must be none or a positive integer duration with unit s, m, or h`. When the limit stops a run, the failure names the limit and says either `from acceptance.timeout` or `the default; set acceptance.timeout in .kogen/project.yaml to raise it, or none to remove it`.

- `LOOP-11` in `spec/prose/04-building.md`: remove the claim `the acceptance command and Quint run with stdin closed; these commands have no time limit`. Say that setup, `shell` calls, fixers, checks and Quint have no time limit in a Build, and that the acceptance command of Build verification is limited: 30 minutes when `commands.acceptance.timeout` is absent, the given duration when it is set, no limit for `none`; at the limit the command's process group is stopped and the pass is red. All commands still run with stdin closed. The rule that stops waiting for a project command with no live process, and the environment rules, keep their meaning.
- `SET-8` in `spec/prose/01-project-setup.md`: name `commands.acceptance.timeout` among the settings, with its accepted values and its default.
- The "Commands" bullet of `spec/reference/configuration-details.md`: remove `stdin closed and no time limit`, agree with `LOOP-11`, and name `commands.acceptance.timeout` with its default of 30 minutes and `none`.

The earlier Intent `k-silence-revert` compares the whole LOOP-11 paragraph with a fixed text that holds the replaced claim. Apply the approved replacement for `.kogen/intents/k-silence-revert/acceptance.feature`; it changes only the expected LOOP-11 paragraph. Write the LOOP-11 paragraph in `spec/prose/04-building.md` exactly as that replacement states it, so the comparison stays exact.

The limits of the Shape and approval steps are neither changed nor restated.

## Decisions
- LOOP-11 says setup, shell calls, fixers, checks and Quint have no time limit in a Build, and the acceptance command of Build verification is limited: 30 minutes when commands.acceptance.timeout is absent, the given duration when it is set, no limit for none; at the limit the command's process group is stopped and the pass is red (decision: D1, round 1) (constraint: Keep the no-live-process rule and the environment rules of LOOP-11 in meaning) (evidence: spec/prose/04-building.md; cli/go.mod) (assumption: the values were read in the source of the pinned kogen-verification and kogen-coordinator modules, which is not tracked in this repository) (source: request)
- SET-8 names commands.acceptance.timeout with its accepted values, its 30 minutes default and the refusal message of another value (decision: D2, round 1) (evidence: spec/prose/01-project-setup.md; cli/go.mod) (assumption: the refusal message was read in the source of the pinned kogen-coordinator module, which is not tracked in this repository) (source: request)
- The Commands bullet of the configuration reference agrees with LOOP-11 and names commands.acceptance.timeout, its 30 minutes default and none (decision: D3, round 1) (evidence: spec/reference/configuration-details.md) (source: request)
- The exact LOOP-11 paragraph expected by the earlier Intent k-silence-revert is replaced by the new paragraph, and every other line of that feature stays as it is (decision: D4, round 1) (constraint: Keep the comparison exact) (evidence: .kogen/intents/k-silence-revert/acceptance.feature) (source: request)
- Only documentation changes: no Go code, component pin or behavior, and the limits of the Shape and approval steps are not changed or restated (decision: D5, round 1) (evidence: cli/go.mod) (source: request)

## Source comparison
- Addressed: Need 1 and its two acceptance items: D1 and the scenario "LOOP-11 states the time limit of the acceptance command".
- Addressed: Need 2 and its acceptance item: D2 and the scenario "SET-8 names the acceptance time limit setting".
- Addressed: Need 3 and its acceptance item: D3 and the scenario "The configuration reference agrees with LOOP-11".
- Addressed: Need 4: D5; nothing about the Shape or approval limits is added.
- Superseded: the LOOP-11 text pinned by `k-silence-revert`: D4. Its old expected text also predates the third acceptance variable, so the replacement carries the current wording of the whole paragraph. Its other scenarios are outside this change and are not required to pass.
- Omitted: the user guide under `docs/` also says that commands have no time limit. The request limits this change to three files under `spec/`, so that sentence stays and needs its own request.

## Tests
- none: documentation wording only, with no executable behavior; the acceptance scenarios check the changed text

## Feasibility
- none
