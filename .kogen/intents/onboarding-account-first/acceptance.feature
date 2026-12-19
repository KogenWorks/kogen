Feature: Account-first provider login
  This feature covers `kogen provider login` with no argument: it asks which account to use and leaves the direct form unchanged.

  Scenario: A terminal login asks the account question with the six choices
    Given onboarding-account-first: a project with a lineup file and an empty home
    When onboarding-account-first: I run kogen provider login on a simulated terminal and stop at the choices
    Then onboarding-account-first: the question and the six choices appear in order

  Scenario: Non-interactive input is refused with usage and no prompt while a terminal is asked
    Given onboarding-account-first: a project with a lineup file and an empty home
    When onboarding-account-first: I run kogen provider login on a simulated terminal and stop at the choices
    And onboarding-account-first: I run kogen provider login with piped empty input
    Then onboarding-account-first: the terminal run asked the question and the piped run exited 2 with usage text and no prompt

  Scenario: Advanced setup offers Chat Completions and then the existing prompts
    Given onboarding-account-first: a project with a lineup file and an empty home
    When onboarding-account-first: I choose Advanced setup then Chat Completions with a base URL and the fake key
    Then onboarding-account-first: the Base URL and API key prompts appear and only Chat Completions is offered
    And onboarding-account-first: an openai-compatible login bound to "https://example.com" is saved
    And onboarding-account-first: the key never appears in the output

  Scenario: The direct form keeps working for scripts
    Given onboarding-account-first: a project with a lineup file and an empty home
    When onboarding-account-first: I run kogen provider login openai-compatible with a piped base URL and key
    Then onboarding-account-first: the run exits 0, prompts for the base URL and key without a menu, and saves the login for "https://example.com"
    And onboarding-account-first: models.yaml is unchanged

  Scenario: The getting-started guide starts with the same question
    Then onboarding-account-first: the getting-started provider section starts with the question and the six choices in order
