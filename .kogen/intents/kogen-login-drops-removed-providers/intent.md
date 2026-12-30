# Refuse removed providers at kogen login

Slug: kogen-login-drops-removed-providers
Model: not applicable — provider name validation, guided menu choices, subcommand removal, and help text matching are stateless
Acceptance:
- .kogen/intents/kogen-login-drops-removed-providers/acceptance.feature
- features/steps/kogen-login-drops-removed-providers__steps.js

Restrict `kogen provider login` to `chatgpt`, `anthropic` and `claude-code`, refusing any other provider name (including `supergrok`, `openai-compatible` and `messages-compatible`) with the ordinary unknown-provider refusal (`kogen provider login: unknown provider '<p>' (supported: chatgpt, anthropic, claude-code)`) and exit 2 without writing a credential file.

Keep the bare interactive `kogen provider login` command, with its guided menu offering only `ChatGPT`, `Claude subscription` and `Anthropic API key` (removing SuperGrok and Advanced setup / custom endpoint).

Remove `kogen provider test` and its `connection tested` credential state from the CLI (`cli/main.go`, `cli/native.go`, `cli/help.go`, `cli/credential_states.go`).

This change edits the shared test helper `test/acceptance/support/handlers.js`. Its `providerHelp` constant lists only the bare `login`, `login chatgpt`, `login anthropic`, `login claude-code` and `list [--json]`. Its `topHelp` constant loses only the `kogen provider test` line. Update `topPage` and `providerPage` in `cli/main.go` and the matching CLI-3 blocks in `spec/prose/09-cli-and-process.md` so all three copies remain byte-identical under `cli/help_pages_spec_test.go`.

Update Zsh completion in `cli/facts.go` and `cli/completion_test.go` so `kogen provider login` completes only `chatgpt`, `anthropic` and `claude-code`, and update the `uninstall` message in `cli/main.go` to drop `SuperGrok`, `OpenAI-compatible`, and their credential, lock and connection files. Update `cli/parse_test.go`, `cli/login_guided_test.go`, `cli/credential_states_test.go`, `cli/providers_guide_test.go` and `cli/readiness/readiness_test.go` where they assert removed names or `provider test`. Vendored copies under `cli/consumes/` are out of scope. README, `docs/` and the rest of `spec/` prose are out of scope.

This change edits protected file features/steps/onboarding-credential-states__steps.js: the request explicitly names features/steps/onboarding-credential-states__steps.js to be updated where it asserts a removed name.

## Retired earlier scenarios

- `onboarding-account-first`: `A terminal login asks the account question with the six choices`
- `onboarding-account-first`: `Advanced setup offers Chat Completions and then the existing prompts`
- `onboarding-account-first`: `The direct form keeps working for scripts`
- `onboarding-account-first`: `The getting-started guide starts with the same question`
- `onboarding-credential-states`: `A passing connection test shows key saved and connection tested, never role verified`
- `onboarding-credential-states`: `A rejected key shows the auth class and drops connection tested`
- `onboarding-credential-states`: `A first byte that never arrives shows the timeout class`
- `onboarding-credential-states`: `The three labels in the CLI are the labels docs/providers.md defines`
- `login-messages-compatible`: `A messages-compatible role completes a streamed tool round-trip after its own login`
- `login-messages-compatible`: `The messages-compatible login is a credential separate from openai-compatible`
- `login-messages-compatible`: `A messages-compatible role without a saved login names the login command`
- `login-messages-compatible`: `The provider list shows the experimental messages-compatible login and never the key`
- `login-messages-compatible`: `An existing openai-compatible login keeps working and is not labeled experimental`
- `provider-catalog-docs`: `Every provider that kogen provider login accepts has a row in the comparison table`
- `provider-catalog-docs`: `The Providers guide documents the direct setup and makes no unqualified claim`
- `provider-list-status-release-assertions`: `The four provider status scenarios pass against an immutable copy of the release archive`
- `provider-list-status-release-assertions`: `The six provider list snapshots are anchored full-output matches with exact states`
- `supergrok-subscription-20261022`: `Kogen's own device login stores one private exact credential`
- `supergrok-subscription-20261022`: `Refused, expired and cancelled device logins keep nothing`
- `supergrok-subscription-20261022`: `Shape, Refine, Build and a fresh Review run on SuperGrok with exact replay and refresh`
- `supergrok-subscription-20261022`: `Rejections, limits and unsupported choices never fall back`
- `supergrok-subscription-20261022`: `Omitting the provider keeps ChatGPT behavior and saved checkpoints exact`
- `k-integrate-pins-20261106t140132z`: `Each lineup preset is a team models file that readiness reads from .kogen/models.yaml`
- `k-integrate-pins-20261106t140132z`: `Readiness's models line takes each role from the host-local lineup over the team lineup`
- `release-held-kogen-coordinator`: `Offline role precedence`

## Decisions
- kogen provider login accepts only chatgpt, anthropic and claude-code; any other provider name including supergrok, openai-compatible and messages-compatible fails with exit 2 and writes no credential file (evidence: cli/main.go; cli/native.go) (source: request)
- The bare interactive kogen provider login menu lists only ChatGPT, Claude subscription and Anthropic API key, removing SuperGrok and Advanced setup (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- kogen provider test and its connection tested credential state are removed from cli/main.go, cli/native.go, cli/help.go and cli/credential_states.go (evidence: cli/main.go; cli/native.go; cli/help.go; cli/credential_states.go) (source: request)
- The topHelp and providerHelp constants in test/acceptance/support/handlers.js, the matching pages in cli/main.go, and the matching CLI-3 blocks in spec/prose/09-cli-and-process.md drop kogen provider test and list only login, login chatgpt, login anthropic, login claude-code and list [--json] (evidence: test/acceptance/support/handlers.js; cli/help_pages_spec_test.go; cli/main.go; spec/prose/09-cli-and-process.md) (source: request)
- Zsh completion in cli/facts.go offers only chatgpt, anthropic and claude-code for kogen provider login, and uninstall text in cli/main.go drops SuperGrok and OpenAI-compatible credentials and connection files (evidence: cli/facts.go; cli/completion_test.go; cli/main.go) (source: request)
- kogen provider login accepts only chatgpt, anthropic and claude-code; any other provider name including supergrok, openai-compatible and messages-compatible fails with exit 2 and writes no credential file (decision: D1, round 1) (evidence: cli/main.go; cli/native.go) (source: request)
- The bare interactive kogen provider login menu lists only ChatGPT, Claude subscription and Anthropic API key, removing SuperGrok and Advanced setup (decision: D2, round 1) (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- kogen provider test and its connection tested credential state are removed from cli/main.go, cli/native.go, cli/help.go and cli/credential_states.go (decision: D3, round 1) (evidence: cli/main.go; cli/native.go; cli/help.go; cli/credential_states.go) (source: request)
- The topHelp and providerHelp constants in test/acceptance/support/handlers.js, the matching pages in cli/main.go, and the matching CLI-3 blocks in spec/prose/09-cli-and-process.md drop kogen provider test and list only login, login chatgpt, login anthropic, login claude-code and list [--json] (decision: D4, round 1) (evidence: test/acceptance/support/handlers.js; cli/help_pages_spec_test.go; cli/main.go; spec/prose/09-cli-and-process.md) (source: request)
- Zsh completion in cli/facts.go offers only chatgpt, anthropic and claude-code for kogen provider login, and uninstall text in cli/main.go drops SuperGrok and OpenAI-compatible credentials and connection files (decision: D5, round 1) (evidence: cli/facts.go; cli/completion_test.go; cli/main.go) (source: request)

## Source comparison
- `kogen provider login` accepted providers: currently `chatgpt`, `supergrok`, `anthropic`, `claude-code`, `openai-compatible`, `messages-compatible` in `cli/main.go`; changed to `chatgpt`, `anthropic`, `claude-code`.
- `kogen provider login` guided menu: currently `ChatGPT`, `Claude subscription`, `Anthropic API key`, `SuperGrok`, `Advanced setup` in `cli/login_guided.go`; changed to `ChatGPT`, `Claude subscription`, `Anthropic API key`.
- `kogen provider test`: currently in `cli/main.go`, `cli/native.go`, `cli/help.go`, `cli/credential_states.go`; removed along with `connection tested`.
- `topHelp` and `providerHelp` in `test/acceptance/support/handlers.js`: updated to drop `kogen provider test` and list only `login`, `login chatgpt`, `login anthropic`, `login claude-code` and `list [--json]`; `cli/main.go` and `spec/prose/09-cli-and-process.md` updated to match.
- Vendored `cli/consumes/`, README, `docs/`, and the rest of `spec/` prose: out of scope per the request.

## Tests
- Removed provider names are refused at kogen provider login without writing a credential file: `acceptance.feature` scenarios for `kogen provider login supergrok`, `kogen provider login openai-compatible` and `kogen provider login messages-compatible` (scenario)
- `kogen provider test` is an unknown subcommand: `acceptance.feature` scenario running `kogen provider test` and updated `cli/parse_test.go` (scenario)
- Bare interactive `kogen provider login` offers only ChatGPT, Claude subscription and Anthropic API key: `acceptance.feature` PTY scenario and updated `cli/login_guided_test.go` (scenario)
- `topHelp`, `providerHelp`, `cli/main.go` help pages and `spec/prose/09-cli-and-process.md` match byte for byte: `acceptance.feature` scenario and existing `cli/help_pages_spec_test.go` (scenario)
- Zsh completion and Go unit tests drop removed names and `provider test`: updated `cli/completion_test.go`, `cli/parse_test.go`, `cli/credential_states_test.go`, `cli/providers_guide_test.go`, `cli/readiness/readiness_test.go` (unit)

## Feasibility
- none
