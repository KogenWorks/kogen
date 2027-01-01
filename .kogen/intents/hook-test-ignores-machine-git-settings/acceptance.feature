# model: none — the change isolates tests from Git settings; it has no state, order or concurrency
Feature: The hook test stays off the machine's Git settings

  Scenario: The tests pass with a user Git configuration that sets a common hooks folder
    Given hook-settings: user and system Git configurations that set a common hooks folder with a rejecting hook
    When hook-settings: the developer runs every test in cli
    Then hook-settings: every test passes
    And hook-settings: the common hooks folder holds only the rejecting hook

  Scenario: The tests pass without any user Git configuration
    Given hook-settings: no user or system Git configuration
    When hook-settings: the developer runs every test in cli
    Then hook-settings: every test passes

  Scenario: Kogen leaves a common hooks folder alone and warns about it
    Given hook-settings: a repository whose user has an empty common hooks folder
    When hook-settings: the user runs kogen init
    Then hook-settings: the warning names the common hooks folder
    And hook-settings: no file is added to the common hooks folder or the repository hooks
