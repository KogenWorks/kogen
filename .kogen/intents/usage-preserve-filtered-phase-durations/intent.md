# Preserve filtered phase durations in usage groups

Slug: usage-preserve-filtered-phase-durations
Model: not applicable — the change is a stateless eligibility rule in a read-only report; there is no state machine
Acceptance:
- .kogen/intents/usage-preserve-filtered-phase-durations/acceptance.feature
- features/steps/usage-preserve-filtered-phase-durations__steps.js

When `kogen intent usage` is given only a `--phase` filter, the groups of its answer show `phase_wall_ms: null` today, although the totals of the same answer keep the measured phase time. After the change, a group of an answer filtered only by `--phase` carries the measured `phase_wall_ms` for its key, summed over the retained `phase_duration` intervals of the filtered phase only. With `--group-by phase --phase build` the Build group has the same `phase_wall_ms` as the Build group of the unfiltered answer and as the selected totals; the same holds for any other recorded phase. With `--group-by slug --phase build` a slug group sums only the Build intervals of that slug, never the intervals of other phases.

The group eligibility is the condition the totals already use: no filter, or exactly one filter that is `--phase`. The existing rule that only the group keys `phase`, `project`, `slug` and `lineage` are attributable, and the existing rule that a group without a matching measured interval stays null, are kept. Every other slice keeps `phase_wall_ms` null: any role, model, effort, slug, outcome, time (`--since`, `--until`) or other filter, a phase filter combined with any other filter, a group key that is not attributable, and a group whose phase has no measured interval. A role filter that happens to match every Build request still gives null. Response time is never substituted for measured phase time. Request counts, token totals and the response schema are unchanged.

The edit is confined to the group loop in `cli/usage.go`: the group eligibility condition and a skip of other phases' durations before the group keys are matched. It is read-only reporting: no provider calls, no change to the project checks, retained evidence, the parsing of the project and slug options, or the phases. No setting, flag, fallback or comment is added. The new Cucumber driver is proven offline against a local fixture with several measured intervals and a second phase, so access to any original run is not needed.

## Decisions
- Group `phase_wall_ms` uses the same eligibility condition as the totals: no filters, or only `--phase`. (evidence: cli/usage.go) (source: request)
- While summing a group's durations under a phase filter, durations whose phase differs from the filter are skipped before the group keys are matched; the existing eligible-key check and the known-duration check stay. (decision: D2, round 1) (evidence: cli/usage.go) (source: request)
- Role, model, time and every other filter, a phase filter combined with another filter, and unsupported group keys keep `phase_wall_ms` null; response time is never used in place of measured phase time. (decision: D3, round 1) (evidence: cli/usage.go) (source: request)
- The response schema, request counts and token totals are unchanged; the edit is confined to `cli/usage.go`, which is not a protected path. (decision: D4, round 1) (evidence: cli/usage.go; .kogen/project.yaml) (source: request)
- Acceptance is an offline CLI driver: a disposable Git project with two retained runs holding several measured intervals of two phases, run through the built `kogen intent usage --json`. Phase names `build`, `review` and `verify` are fixture values chosen so that request phases and interval phases match. (decision: D5, round 1) (evidence: cli/usage.go; cli/export_test.go; features/steps/cli-refuse-empty-project-on-reads__steps.js) (assumption: the fixture's phase names stand in for the recorded names; the user confirms matching request and interval phase names is the intended grouping) (source: request)
- The new driver disables the inherited deadline on every asynchronous Cucumber registration, each step and the hook individually (`timeout: -1`), including the fixture startup and teardown, and its child processes have no deadlines. (decision: D6, round 1) (evidence: features/steps/cli-refuse-empty-project-on-reads__steps.js) (source: request)
- Existing tracked files and existing acceptance drivers are left untouched during shaping; no collection-size scenario is added because the operation is a bounded in-memory sum over retained rows and the request gives no work bound. (decision: D7, round 1) (evidence: cli/usage.go) (source: request)
- Group phase_wall_ms uses the totals' eligibility (no filters or only --phase) and skips other phases' durations before matching group keys. (decision: D1, round 1) (constraint: only cli/usage.go changes) (constraint: keep eligible-key and known-duration checks) (evidence: cli/usage.go) (assumption: Scratch run (outside the checkout) of the driver passed 3/3 against a copy with this fix and failed 3/3 on the unchanged copy; Kogen readiness is authoritative.) (source: request)

## Source comparison
- Wanted 1 (a phase-only filter keeps the measured group time equal to the unfiltered group and to the selected totals, for Build and another phase; slug groups sum only that phase's intervals; counts, tokens and schema preserved; unsupported keys unattributed): addressed by scenarios 1 and 2 of the feature.
- Wanted 2 (null for missing measurements, role, model and time filters, a role filter matching all Build requests; no response-time substitution): addressed by scenario 3.
- Wanted 3 (offline proof with a multi-interval, two-phase fixture; read-only repair; checks, evidence, project and slug option parsing and phase behavior preserved; no provider calls): addressed by the fixture, the single-file edit scope and the `--slug` and `--project` use in the scenarios.
- Wanted 4 (no edits to tracked files or drivers during Shape; new driver only; disposable copy for scratch checks): addressed; only the new feature and driver are proposed.
- Wanted 5 (no deadlines on every registration, step, hook and child process of the new driver): addressed by D6 and the driver.
- Request background (e248aac4 local fix, earlier attempts returning null, `go test -run Usage -count=1 .` in cli): used as evidence of the intended edit; the existing Usage Go tests stay and must keep passing.

## Tests
- A phase-only filter keeps each phase's measured time in its group, equal to the unfiltered group and the totals, with unchanged counts, tokens and response fields: `.kogen/intents/usage-preserve-filtered-phase-durations/acceptance.feature` first scenario (scenario)
- A slug (and phase plus slug) group under a phase filter sums only that phase's intervals: second scenario of the same feature (scenario)
- Role, model, time, slug, phase-plus-other filters, unsupported group keys and a phase without measured intervals keep null: third scenario of the same feature (scenario)
- The unchanged usage behavior keeps passing: `cli/usage_test.go` Usage tests (existing)

## Feasibility
- none
