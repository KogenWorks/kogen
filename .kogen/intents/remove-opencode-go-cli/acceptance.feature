Feature: Remove OpenCode Go provider from Kogen CLI
  This feature checks that the CLI refuses the retired opencode-go provider, omits it
  from provider status, help, guided sign-in and shell completion, and passes the
  kogen-loop consumes and installed key-login Go tests without naming it.

  Scenario: Signing in with the retired provider name is refused
    Given remove-opencode-go-cli: a built kogen binary and an empty home
    When remove-opencode-go-cli: I run kogen provider login opencode-go with empty input
    Then remove-opencode-go-cli: the command exits with code 2
    And remove-opencode-go-cli: stdout reports unknown provider "opencode-go" without naming it in the supported list

  Scenario: Provider status lists only offered providers on an empty home
    Given remove-opencode-go-cli: a built kogen binary and an empty home
    When remove-opencode-go-cli: I run kogen provider list
    Then remove-opencode-go-cli: the command exits with code 0
    And remove-opencode-go-cli: stdout lists the offered providers and no line for "opencode-go"

  Scenario: Provider help, guided sign-in and shell completion omit the retired provider
    Given remove-opencode-go-cli: a built kogen binary and an empty home
    When remove-opencode-go-cli: I inspect provider login help, provider usage, guided sign-in and zsh completion
    Then remove-opencode-go-cli: provider login help and provider usage omit "opencode-go" and "OpenCode Go"
    And remove-opencode-go-cli: guided sign-in lists the five remaining account choices without "OpenCode Go"
    And remove-opencode-go-cli: zsh completion omits "opencode-go" and keeps the offered login providers

  Scenario: Consumes and installed key login Go tests pass without naming the retired provider
    Given remove-opencode-go-cli: the repository checkout
    When remove-opencode-go-cli: I run the kogen-loop consumes tests and TestInstalledKeyLoginUnderPipesAndATerminal
    Then remove-opencode-go-cli: both Go test runs pass
    And remove-opencode-go-cli: no test file under "cli/consumes/kogen-loop" contains "opencode-go" or "OpenCode Go"
