# Keep the hook test off the machine's Git settings

Slug: hook-test-ignores-machine-git-settings
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Keep the hook test off the machine's Git settings

Slug: hook-test-ignores-machine-git-settings

### Problem

`TestInitHookKeepsIntentsOutOfCodeCommits` in `cli/intent_hook_test.go` fails on every machine whose user has set a common folder for Git hooks (`core.hooksPath`). Kogen behaves rightly there: it adds no hook and says so. The test throws that warning away and then expects the hook to have worked: it finds `.kogen/intents/greeting/intent.md` in the commit.

One of our Macs has this setting. Since the test came in on 1 January, every check of a new component against Kogen fails there, and each time a repair of Kogen is queued that has nothing to repair (kogen-build 3874f1d4 and kogen-loop 997220a5).

### Need

- The test gives the same result whatever the user's or the system's Git settings say. It uses only the settings of the repository it makes.
- A second test covers the other case: with a common hooks folder set, Kogen adds no hook, leaves that folder alone and prints the warning.
- Other tests in `cli` that make commits are looked at for the same fault; the Intent names those that were changed.

### Acceptance

1. `go test ./...` in `cli` passes with a user Git configuration that sets `core.hooksPath` to an existing folder.
2. It passes without any user Git configuration.
3. With a common hooks folder, the warning names that folder, and no file is added to it.
