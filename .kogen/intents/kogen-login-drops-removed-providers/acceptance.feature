Feature: Refuse removed providers at kogen login
  This feature verifies that kogen provider login accepts only chatgpt, anthropic and claude-code, that kogen provider test is removed, that the guided login menu offers only the three supported accounts, and that topHelp, providerHelp and spec chapter 09 match.

  Scenario: Refuse supergrok at kogen provider login
    Given kogen-login-drops-removed-providers: a built kogen binary and an empty home
    When kogen-login-drops-removed-providers: I run kogen provider login for "supergrok" with piped input
    Then kogen-login-drops-removed-providers: the command exits 2 with the unknown-provider refusal for "supergrok" and writes no credential file

  Scenario: Refuse openai-compatible at kogen provider login
    Given kogen-login-drops-removed-providers: a built kogen binary and an empty home
    When kogen-login-drops-removed-providers: I run kogen provider login for "openai-compatible" with piped input
    Then kogen-login-drops-removed-providers: the command exits 2 with the unknown-provider refusal for "openai-compatible" and writes no credential file

  Scenario: Refuse messages-compatible at kogen provider login
    Given kogen-login-drops-removed-providers: a built kogen binary and an empty home
    When kogen-login-drops-removed-providers: I run kogen provider login for "messages-compatible" with piped input
    Then kogen-login-drops-removed-providers: the command exits 2 with the unknown-provider refusal for "messages-compatible" and writes no credential file

  Scenario: kogen provider test is an unknown subcommand
    Given kogen-login-drops-removed-providers: a built kogen binary and an empty home
    When kogen-login-drops-removed-providers: I run kogen provider test
    Then kogen-login-drops-removed-providers: the command exits 2 with unknown command "test"

  Scenario: Bare interactive kogen provider login offers only the three supported accounts
    Given kogen-login-drops-removed-providers: a built kogen binary and an empty home
    When kogen-login-drops-removed-providers: I run bare kogen provider login on a simulated terminal
    Then kogen-login-drops-removed-providers: the guided login menu offers exactly ChatGPT, Claude subscription and Anthropic API key

  Scenario: Help constants and spec help chapters match the remaining commands
    Given kogen-login-drops-removed-providers: the handlers helper and spec chapter 09 are readable
    Then kogen-login-drops-removed-providers: topHelp and providerHelp match the remaining commands and spec chapter 09 matches them byte for byte
