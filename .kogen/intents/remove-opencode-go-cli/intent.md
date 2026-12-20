# Remove OpenCode Go provider from Kogen CLI

Slug: remove-opencode-go-cli
Model: not applicable — removing one retired provider from CLI menus, status output, tests and docs has no state machine or interacting state transitions
Acceptance:
- .kogen/intents/remove-opencode-go-cli/acceptance.feature
- features/steps/remove-opencode-go-cli__steps.js

Remove the retired OpenCode Go subscription provider (`opencode-go`) from the Kogen CLI, tests, spec scenarios, documentation, reference notes and presets so this repository passes both with the bundled Loop under `cli/third_party/kogen-loop` (which still includes `opencode-go`) and with the next Loop release (which dropped it in `kogen-loop 3897229`).

Outcomes and boundaries:
- **CLI sign-in, help, guided login and completion.** Remove `opencode-go` from `loginProviders`, `providerPage`, and the unknown-provider message in `cli/main.go`. Remove `OpenCode Go` from `accountChoices`, `accountProviders`, and the key-prompt switch in `cli/login_guided.go`. Remove `OpenCode Go` and `opencode-go` from `provider login` help in `cli/help.go`, and remove `opencode-go` from `zshCompletion` in `cli/facts.go`. Add no fallback or alias for `opencode-go`.
- **Provider status output.** In `cli/native.go`, filter `provider.Status(home)` in `kogen provider list` (the CLI status command) to keep only providers offered by the CLI (`loginProviders`) before printing status lines and deriving `states <provider>` lines. Output is then identical with both the bundled Loop and the new Loop, with no line for `opencode-go`.
- **Retired checks and updated tests.**
  - `cli/login_installed_test.go`: remove `"opencode-go"` from `TestInstalledKeyLoginUnderPipesAndATerminal` (keeping `"anthropic"` and `"openai-compatible"`).
  - `cli/consumes/kogen-loop/provider_catalog_test.go`: update `TestLookupFindsTheProvidersKogenKnows`, `TestStatusListsTheLocalLoginsInCatalogOrder`, `TestStatusSaysWhenASavedLoginCannotBeUsed`, and `TestRequireLoginRefusesARoleWithoutAStoredLogin` so catalog and status expectations name only offered providers and pass whether or not the bundled Loop still includes the retired provider.
  - `cli/consumes/kogen-loop/provider_login_test.go`: update `TestStdinInputReadsTheProcessStandardInput`, `TestLoginSavesAKeyReadFromTheInput`, `TestLoginRefusalsAreProviderErrorsWithExit4`, and `TestLoginSignsInToChatGPTThroughTheRedirectFunc` to use `anthropic` wherever a key-login example is needed. No test file under `cli/consumes/kogen-loop` may name `opencode-go` or `OpenCode Go` afterwards; also update `cli/consumes/kogen-loop/README.md`.
  - Update the CLI unit tests tied to the retired provider (`cli/parse_test.go`, `cli/completion_test.go`, `cli/login_guided_test.go`, `cli/providers_guide_test.go`, `cli/credential_states_test.go`).
  - Update `spec/features/08-chatgpt.feature` (the four `kogen provider list` status scenarios starting at lines 10, 29, 278 and 295), `spec/features/09-cli-and-process.feature` (the unknown-provider example), and `test/acceptance/support/handlers.js` (`providerHelp`).
- **Docs, spec prose, reference and presets.** Update `docs/providers.md`, `docs/getting-started.md`, `docs/configuration.md`, `spec/prose/08-chatgpt.md`, `spec/prose/09-cli-and-process.md`, `spec/reference/configuration-details.md`, and `spec/reference/usage.md` so none present `opencode-go` as available. Remove `spec/reference/presets/opencode-go-only.yaml` (and `spec/reference/presets/supergrok-opencode-go.yaml` if it exists only to pair with `opencode-go`) and update `spec/reference/presets/three-subscriptions.yaml` so no preset offers `opencode-go`.
- **Protected and unchanged.** Do not edit anything under `cli/third_party/kogen-loop`, `cli/loop-pin.json`, `cli/go.mod`, or `cli/go.sum`. Keep unchanged: every other provider (`chatgpt`, `supergrok`, `anthropic`, `claude-code`, `openai-compatible`, `messages-compatible`), the generic OpenAI-compatible route, Go language support, saved credential files on disk (nothing deletes them), the uninstall hint (`cli/main.go`, `spec/features/10-install-and-uninstall.feature`, `spec/prose/10-install-and-uninstall.md`), the records under `.kogen/intents`, and the step files of earlier Intents under `features/steps`.

## Decisions
- Remove opencode-go from CLI sign-in, usage text, help, guided login and zsh completion, with no fallback or alias (decision: D1, round 1) (constraint: kogen provider login opencode-go exits non-zero with the unknown-provider message and supported list omitting opencode-go) (constraint: No edit under cli/third_party/kogen-loop, cli/loop-pin.json, cli/go.mod or cli/go.sum) (evidence: cli/main.go; cli/login_guided.go; cli/help.go; cli/facts.go) (source: request)
- Filter provider.Status output in kogen provider list (the CLI status command) to offered providers only so no line for opencode-go is printed with either the bundled or new Loop (decision: D2, round 1) (constraint: kogen provider list prints no line for opencode-go on both the bundled Loop and the new Loop) (constraint: Saved credential files on disk are never deleted and the uninstall hint stays unchanged) (evidence: cli/native.go; cli/main.go; cli/credential_states.go; spec/features/08-chatgpt.feature) (source: request)
- Update CLI tests, kogen-loop consumes tests and spec scenarios to use anthropic as the key-login example, pass with either Loop, and leave no test file under cli/consumes/kogen-loop naming the retired provider (decision: D3, round 1) (constraint: No test file under cli/consumes/kogen-loop names opencode-go or OpenCode Go) (constraint: Records under .kogen/intents and step files of earlier Intents under features/steps remain unchanged) (evidence: cli/login_installed_test.go; cli/consumes/kogen-loop/provider_catalog_test.go; cli/consumes/kogen-loop/provider_login_test.go; spec/features/08-chatgpt.feature; spec/features/09-cli-and-process.feature) (source: request)
- Update docs, spec prose, reference and presets so none present opencode-go as available, and remove presets that exist only for it (decision: D4, round 1) (constraint: Remove spec/reference/presets/opencode-go-only.yaml and stop offering opencode-go in docs, spec prose, reference and remaining presets) (evidence: docs/providers.md; docs/getting-started.md; docs/configuration.md; spec/prose/09-cli-and-process.md; spec/reference/configuration-details.md; spec/reference/presets/opencode-go-only.yaml; spec/reference/presets/supergrok-opencode-go.yaml; spec/reference/presets/three-subscriptions.yaml) (source: request)

## Source comparison
- Request Need 1 (refuse retired provider sign-in, remove from supported list, guided sign-in, help, usage text, shell completion): addressed in D1, `cli/main.go`, `cli/login_guided.go`, `cli/help.go`, `cli/facts.go`, and acceptance scenarios 1 and 3.
- Request Need 2 (`kogen provider status` prints lines only for offered providers with either Loop): addressed in D2 and `cli/native.go` (`kogen provider list`, the CLI status command exercised by `spec/features/08-chatgpt.feature` lines 10, 29, 278 and 295), and acceptance scenario 2.
- Request Need 3 (tests and scenarios pass with either Loop; `anthropic` used as key-login example; no test file under `cli/consumes/kogen-loop` names the retired provider; retired-only checks removed): addressed in D3, `cli/login_installed_test.go`, `cli/consumes/kogen-loop/provider_catalog_test.go`, `cli/consumes/kogen-loop/provider_login_test.go`, `spec/features/08-chatgpt.feature`, and acceptance scenario 4.
- Request Need 4 (docs, spec text, reference and presets no longer present the provider as available; preset existing only for it removed): addressed in D4, `docs/providers.md`, `docs/getting-started.md`, `docs/configuration.md`, `spec/prose/`, `spec/reference/`, `spec/reference/presets/`, and One-time proofs.
- Request Keep unchanged / Not wanted (protected files untouched, other providers and generic OpenAI-compatible route unchanged, saved credentials untouched, uninstall hint unchanged, `.kogen/intents` and earlier `features/steps` unchanged, no fallback/alias): preserved in prose and D1–D3.

## Tests
- Retired provider login is refused without listing it as supported: update `TestParseGrammarCLI2` and `TestParseHelpPagesCLI3` in `cli/parse_test.go` and run acceptance scenario 1 (scenario)
- Provider status lists only offered providers on an empty home with the bundled Loop: update `spec/features/08-chatgpt.feature` and run acceptance scenario 2 (scenario)
- Provider login help, provider usage, guided sign-in and zsh completion omit the retired provider: update `cli/completion_test.go`, `cli/login_guided_test.go`, `spec/features/09-cli-and-process.feature`, `test/acceptance/support/handlers.js` and run acceptance scenario 3 (scenario)
- Installed key-login tests and `cli/consumes/kogen-loop` tests pass with either Loop without naming the retired provider: update `cli/login_installed_test.go`, `cli/consumes/kogen-loop/provider_catalog_test.go`, `cli/consumes/kogen-loop/provider_login_test.go` and run acceptance scenario 4 (integration)
- Providers guide matches accepted provider names: update `cli/providers_guide_test.go` and `docs/providers.md` (unit)
- Uninstall hint stays unchanged: `spec/features/10-install-and-uninstall.feature` continues to pass unchanged (existing)

## One-time proofs
- retired-preset-removed: `test ! -e spec/reference/presets/opencode-go-only.yaml`
- docs-and-presets-omit-opencode-go: `! grep -qiE 'opencode-go|OpenCode Go' docs/providers.md docs/getting-started.md docs/configuration.md spec/reference/presets/*.yaml`

## Feasibility
- none
