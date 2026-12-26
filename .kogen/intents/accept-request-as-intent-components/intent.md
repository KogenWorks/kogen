# Add the request Intent opt-in to kogen

Slug: accept-request-as-intent-components
Model: not applicable — one environment variable is removed from the environment at a fixed point, and the rest is help text, tests and documentation
Acceptance:
- .kogen/intents/accept-request-as-intent-components/acceptance.feature
- features/steps/accept-request-as-intent-components__steps.js

The next component releases let a caller opt in per run with `KOGEN_SHAPE_REQUEST_INTENT=1` to write a request directly as the Intent without a model; model shaping stays the default. This change makes `kogen` ready for that: it controls which process environment keeps the variable, and the help text, README and specification describe the opt-in. The shaping, building and reviewing behaviour itself comes from the components and is not implemented here. The request's source is branch lab/tiny-kogen-shape, tree f09cb3c307ca635c570c17b78625a03ebee4a3e1; this Intent states what must be true without it.

## Changes

- `cli/engine.go`: unset `KOGEN_SHAPE_REQUEST_INTENT` from the process environment before creating the session for non-shape commands, so neither the session nor project commands inherit it, and right after creating the session for `shape`, so `shape.Shape` reads the opt-in from `s.Env`. The updated `kogen-shaping` strips it from `s.Env` before running project commands; the version used now does not.
- `cli/approve_deadline_test.go`, `cli/buildprogram/helper_test.go`, `cli/run_record_test.go`: the test helpers strip `KOGEN_SHAPE_REQUEST_INTENT` from the parent environment, so the suite passes with it set.
- `cli/request_intent_env_test.go` (new): `TestApproveDoesNotPassRequestIntentEnvToProjectCommands` verifies that `kogen intent approve`, run with the variable set, does not pass it to project setup or acceptance commands, and that both commands ran.
- `cli/help_test.go`: add `TestHelpDocumentsRequestIntentOptIn`, checking that `intent shape` help documents `KOGEN_SHAPE_REQUEST_INTENT=1`, `scripts/screen` and protected or earlier-Intent paths.
- `cli/help.go`: the prerequisites of `intent shape` say that with `KOGEN_SHAPE_REQUEST_INTENT=1`, in a project without an executable `scripts/screen` and with no pending questions, a request that names no protected or earlier-Intent path becomes the Intent without a model or login. The words `protected or earlier-Intent path` appear.
- `README.md`: say that a feature is shaped and approved as before, or that a run can opt in with `KOGEN_SHAPE_REQUEST_INTENT=1` to use the request itself as the Intent without a model, and that the Build runs the Intent's scenarios if it has any.
- `spec/README.md` and `spec/prose/` chapters 01, 02, 04 and 06, as below.

## Behaviour the documents describe

Chapter 02 gets a section headed `## The request as the Intent`, placed before `## The Intent`, stating:

- By default a model shapes every request. `KOGEN_SHAPE_REQUEST_INTENT` unset, empty or `0` keeps the default; `1` opts in for that run; any other value is refused as `environment/shape_request_intent` (exit 3).
- The opt-in applies only in a project without an executable `scripts/screen` and with no pending shaping questions. `kogen intent shape` then calls no model and needs no provider login: it writes `intent.md` itself, with a title, the line `Model: not applicable — the request is the whole contract`, an empty `Acceptance:` list and the request under `## Request`. Such a request Intent has no `acceptance.feature`, scenarios or shaping questions.
- Fresh shaping falls through to the model in the same run when the request names a protected or historical path the Build guards: `.kogen/project.yaml`, `.kogen/models.yaml`, `.kogen/local/models.yaml`, `.kogen/local/checks.yaml`, bare `project.yaml` or `models.yaml`, any path or pattern under `protect:`, a path glob matching any of those (such as `.kogen/*.yaml`), or an earlier Intent's folder, listed acceptance files or `<slug>__` / `<slug_with_underscores>_` step files. This holds with a leading `@`, `./`, leading `/`, a directory prefix, sentence punctuation or Markdown emphasis, in any combination.
- Forms not detected include shell brace expressions (such as `.kogen/{project,models}.yaml`), a protected folder named only as a word without a trailing slash (such as "the `third_party` directory" or "the `rules` folder"), and a request naming no path that still asks to change protected or historical material.
- Kogen does not pass `KOGEN_SHAPE_REQUEST_INTENT` on to project commands.
- `--revise` on an existing request Intent appends the new text under `### Correction` without a model, and refuses (`request/protected_file`, exit 1) when the correction names a protected or historical path.
- A blank request is refused by `kogen intent shape` as `intent/request_unavailable` (exit 2). Without pending questions, an input that only holds answers (`request/answers_file`, exit 2) and the request-check refusals (`request/needs_rewrite`, exit 1) are refused without writing an Intent.
- The rest of chapter 02, outside this section, is about an Intent that a model writes.

Other chapters:

- Chapter 01, SET-6: shaping by a model, and building and reviewing an Intent a model wrote, give `README.md` to their models; a request Intent (chapter 02) is built and reviewed without it and without the testing rules. The shaper, and the builder and reviewer of an Intent a model wrote, get the testing rules. Use the words `request Intent (chapter 02)`.
- Chapter 04, LOOP-2: the first message of a request Intent (chapter 02) is shorter. It has the Intent, the model when present, the configured commands, the protected paths and short working rules, and no `README.md`, testing rules, source line, file list or acceptance feature; a command-line agent then runs with only that role text and a few tools.
- Chapter 06, REV-2: for a request Intent (chapter 02) there is no `acceptance.feature`, and the reviewer gets neither `docs/testing-rules.md` nor `README.md`.
- `spec/README.md`, the Testing rules bullet: the shaper, and the builder and reviewer of an Intent a model wrote, each get its text.

## Request commands

Each exits 0 on the finished tree:

```sh
grep -q 'KOGEN_SHAPE_REQUEST_INTENT=1' README.md
grep -q 'KOGEN_SHAPE_REQUEST_INTENT=1' cli/help.go
grep -q 'KOGEN_SHAPE_REQUEST_INTENT' cli/engine.go
grep -q 'KOGEN_SHAPE_REQUEST_INTENT=' cli/run_record_test.go
test "$(cd cli && go test . -run '^TestHelpDocumentsRequestIntentOptIn$|^TestApproveDoesNotPassRequestIntentEnvToProjectCommands$' -v | grep -c '^--- PASS')" -eq 2
grep -q '^## The request as the Intent$' spec/prose/02-shaping.md
grep -q 'request Intent (chapter 02)' spec/prose/01-project-setup.md && grep -q 'request Intent (chapter 02)' spec/prose/04-building.md && grep -q 'request Intent (chapter 02)' spec/prose/06-reviewing.md
grep -q 'builder and reviewer of an Intent a model wrote' spec/README.md
```

## Proof size

The step file builds its own small project and a refusing provider because no existing step observes which environment the project commands of `approve` and `shape` receive.

## Decisions
- Component versions in `cli/go.mod` and `cli/go.sum` stay as they are, and default shaping remains model-backed, so existing test fixtures, consumer tests and test binary builds stay unchanged (decision: D1, round 1) (constraint: `cli/go.mod` and `cli/go.sum` do not change) (evidence: cli/go.mod; cli/engine.go) (source: request)
- `cli/engine.go` unsets `KOGEN_SHAPE_REQUEST_INTENT` before creating the session for every command except `shape`, and right after creating the session for `shape` (decision: D2, round 1) (constraint: The `shape` session keeps the caller's value in `s.Env`) (evidence: cli/engine.go) (source: request)
- With the component versions of this checkout, project commands run by `kogen intent shape` still receive the variable, while the documents describe the opt-in behaviour of the next component releases, including `shape` stripping it from project commands (decision: D3, round 1) (evidence: cli/go.mod; cli/engine.go) (source: request)
- Acceptance observes the help text and the environment of `approve` and `shape` by running the built program instead of running the two Go tests that the Build writes, and the request's `go test` command must still exit 0 on the finished tree (decision: D4, round 1) (evidence: cli/help_test.go; cli/approve_deadline_test.go) (source: request)
- The documents take the refusal codes, the form of a request Intent and the `--revise` behaviour from the source change the request names, as restated in this Intent (decision: D5, round 1) (assumption: the next component releases behave as the source change at tree f09cb3c307ca635c570c17b78625a03ebee4a3e1 describes; that change is not part of this checkout) (source: request)

## Source comparison
- Opt-in per run with `KOGEN_SHAPE_REQUEST_INTENT=1`, model shaping the default: addressed (Changes; Behaviour the documents describe; D1).
- Component versions in `cli/go.mod` and `cli/go.sum` unchanged, fixtures, consumer tests and test binary builds unchanged: addressed (D1).
- Environment stripping in `cli/engine.go` for non-shape commands and `shape`, `shape.Shape`, `s.Env`, `kogen-shaping`: addressed (Changes; D2; scenario "Only intent shape keeps the opt-in in its session").
- Test helpers in `cli/approve_deadline_test.go`, `cli/buildprogram/helper_test.go`, `cli/run_record_test.go`: addressed (Changes; Tests).
- `cli/request_intent_env_test.go` and `kogen intent approve`: addressed (Changes; Tests; same behaviour observed in acceptance).
- `README.md`, `cli/help.go`, `spec/README.md`, chapters 01, 02, 04, 06 and every listed detail (fallthrough forms, undetected forms, `scripts/screen`, pending questions, `intent/request_unavailable`, `--revise`, build and review without `README.md` or testing rules, not yet in the released program): addressed (Changes; Behaviour the documents describe; D3).
- `cli/help_test.go` and `TestHelpDocumentsRequestIntentOptIn`: addressed (Changes; Tests).
- Whole suite passes unset and with `KOGEN_SHAPE_REQUEST_INTENT=1`: addressed (Tests); not part of acceptance because a whole suite run exceeds the step limit.
- Eight acceptance commands: seven are acceptance scenarios; the `go test` command is kept under Request commands and checked on the finished tree (D4).
- Added from the source change, not in the request text: `environment/shape_request_intent`, the request Intent's lines, `### Correction`, `request/protected_file`, `request/answers_file`, `request/needs_rewrite` (D5).
- Lab experiment figures: background evidence only, not a requirement.
- Conflicting or superseded: none.

## Tests
- `intent shape` help documents `KOGEN_SHAPE_REQUEST_INTENT=1`, `scripts/screen` and protected or earlier-Intent paths: add `TestHelpDocumentsRequestIntentOptIn` in cli/help_test.go (unit)
- `kogen intent approve` does not pass `KOGEN_SHAPE_REQUEST_INTENT` to project setup or acceptance commands: add `TestApproveDoesNotPassRequestIntentEnvToProjectCommands` in cli/request_intent_env_test.go (integration)
- Only `kogen intent shape` keeps `KOGEN_SHAPE_REQUEST_INTENT` in its session: the acceptance scenario of that name (scenario)
- The suite passes with `KOGEN_SHAPE_REQUEST_INTENT` unset and set to 1: run `sh test/suite.sh` and `KOGEN_SHAPE_REQUEST_INTENT=1 sh test/suite.sh` with the three helpers stripping the variable (existing)
- README, help source and specification describe the opt-in: the file check scenarios of acceptance.feature (scenario)

## Feasibility
- On the unchanged tree all 9 scenarios failed in a scratch copy outside the checkout. (probe 1: exit 1, 7 s)
- With the control overlay applied, 8 scenarios passed and only the chapter 02 heading scenario failed, which controls.json lists as unproven. (probe 2: exit 1, 9 s)
- With the source change's edits, unsetting the variable for every command before the session made the `shape` step fail. (probe 3: exit 1, 9 s)
- With the source change's two tests and `KOGEN_SHAPE_REQUEST_INTENT=1`, the request's `go test` command exited 0. (probe 4: exit 0, 11 s)
