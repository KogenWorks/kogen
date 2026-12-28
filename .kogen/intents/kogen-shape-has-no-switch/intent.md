# Kogen shape has no switch

Slug: kogen-shape-has-no-switch
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shape-has-no-switch


Depends-on: kogen-shaping/73f0bcb9-3353-4f3d-a814-a94654706f9a
### Problem

The pinned Shape component decides from the request text whether a model shapes it, and reads no variable. Kogen still names `KOGEN_SHAPE_REQUEST_INTENT`: the program handles it, and the help, the root readme and the spec tell people to set it to skip the model.

### Need

Remove the variable from Kogen and describe the one behaviour. A caller that still sets it is not refused, and it changes nothing.

- `cli/engine.go`: remove the two places that unset the variable.
- `cli/help.go`, the entry of `intent shape`: replace the text about the variable with the first fixed text below.
- `spec/prose/02-shaping.md`: the section on the request as the Intent states the second fixed text below in place of the variable, keeps its list of protected paths and its rules on revision and refusals, and drops the sentence on passing the variable to project commands.
- `README.md`: the line about shaping says the same in a person's words, with the words `every other request is shaped by the model`.
- Tests: delete `cli/request_intent_env_test.go`; follow the new help text in `cli/help_test.go`; drop the variable from `cli/run_record_test.go`, `cli/approve_deadline_test.go` and `cli/buildprogram/helper_test.go`.

Fixed text for the help:

-----BEGIN HELP-----
An initialized project. A shaped request (Problem, Need and Acceptance with a check) that names no protected or earlier-Intent path, in a project without an executable scripts/screen and with no pending questions, becomes the Intent without a model or login; every other request is shaped by the model and needs a provider login.
-----END HELP-----

Fixed text for the spec:

-----BEGIN SPEC-----
A request is shaped when it has Problem, Need and Acceptance sections outside code fences, each opened by a level-1 or level-2 heading or by a line holding only that name (plain or bold), each with content (subheadings and dividers are not content), and Acceptance holds a non-empty fenced code block, a list item of 5 or more words, or a paragraph of 5 or more words with a code span. A shaped request becomes the Intent without a model; every other request is shaped by the model in the same run.
-----END SPEC-----

Unchanged: the pinned components, every other help entry and every exit code. Earlier Intents are history; the unit tests stay green.

### Acceptance

Each fails on main and passes after, run from the repository root.

- The variable is gone: `! grep -rn 'KOGEN_SHAPE_REQUEST_INTENT' README.md spec cli --include='*.go' --include='*.md'`
- The help says which request needs a model: `grep -qF 'every other request is shaped by the model' cli/help.go`
- The spec and the readme say it too: `grep -qF 'every other request is shaped by the model' spec/prose/02-shaping.md && grep -qF 'every other request is shaped by the model' README.md`


Landed prerequisites:
kogen-shaping/73f0bcb9-3353-4f3d-a814-a94654706f9a ce4c346b8fe0b43a7c07cac1358774c66ca80459
