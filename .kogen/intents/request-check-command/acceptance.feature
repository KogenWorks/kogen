@request-check-command
Feature: Check a request before it is shaped
  This feature runs the built Kogen CLI in a small temporary Git project. The model is a local
  stand-in on a loopback port, so nothing signs in and nothing reaches the network.

  Background:
    Given request-check-command: a project and the request
      """
      # Upload limits

      Uploads are limited to 1,000 rows.

      Keep the upload page as it is.

      Uploads have no row limit.
      """

  Scenario: A contradiction is printed with both lines, their numbers and the reason
    Given request-check-command: the model reports "Uploads are limited to 1,000 rows." against "Uploads have no row limit." because "a limit and no limit exclude each other"
    When request-check-command: I run "kogen intent check-request request.md --project project"
    Then request-check-command: the exit code is 5
    And request-check-command: the output gives line 3 "Uploads are limited to 1,000 rows." and line 7 "Uploads have no row limit."
    And request-check-command: the output contains "a limit and no limit exclude each other"
    And request-check-command: the project has the Git status and the Intents it had before

  Scenario: A contradiction in a request on standard input is one JSON object
    Given request-check-command: the model reports "Uploads are limited to 1,000 rows." against "Uploads have no row limit." because "a limit and no limit exclude each other"
    When request-check-command: I run "kogen intent check-request - --json" inside the project with the request on standard input
    Then request-check-command: the exit code is 5
    And request-check-command: the output is one JSON object equal to
      """
      {"findings": [{"kind": "contradiction", "lines": [3, 7],
        "quotes": ["Uploads are limited to 1,000 rows.", "Uploads have no row limit."],
        "why": "a limit and no limit exclude each other"}]}
      """
    And request-check-command: the project has the Git status and the Intents it had before

  Scenario: A request without a contradiction
    Given request-check-command: the model reports no contradiction
    When request-check-command: I run "kogen intent check-request request.md --project project"
    Then request-check-command: the exit code is 0
    And request-check-command: the output is "No contradiction found in the request."
    And request-check-command: the project has the Git status and the Intents it had before
    When request-check-command: I run "kogen intent check-request request.md --project project --json"
    Then request-check-command: the exit code is 0
    And request-check-command: the output is one JSON object equal to
      """
      {"findings": []}
      """

  Scenario Outline: A check that could not be made is an error
    Given request-check-command: the model answers every call with an error
    When request-check-command: I run "<command>"
    Then request-check-command: the exit code is neither 0 nor 5
    And request-check-command: the output is an error line of Kogen
    And request-check-command: the output does not contain "No contradiction found"
    And request-check-command: the project has the Git status and the Intents it had before

    Examples:
      | command                                                        |
      | kogen intent check-request request.md --project project        |
      | kogen intent check-request request.md --project project --json |

  Scenario: A finding of the model-free check is printed as Shape prints it
    Given request-check-command: a project and the request
      """
      Add calc.is_even(n).

      ## Acceptance
      1. Four is even. Outcome: is_even(4) returns true.
      2. Even accepted. Outcome: true is returned by is_even(4).
      """
    And request-check-command: kogen intent shape refuses the request with 1 finding line
    When request-check-command: I run "kogen intent check-request request.md --project project"
    Then request-check-command: the exit code is 5
    And request-check-command: the output has the finding line that kogen intent shape printed
    When request-check-command: I run "kogen intent check-request request.md --project project --json"
    Then request-check-command: the exit code is 5
    And request-check-command: the JSON findings are that line with the kind "request"

  Scenario: The command is listed where the other Intent commands are
    When request-check-command: I run "kogen intent check-request --help"
    Then request-check-command: the exit code is 0
    And request-check-command: the output contains "Usage: kogen intent check-request <file|-> [--json] [--project DIR]"
    When request-check-command: I run "kogen intent"
    Then request-check-command: the exit code is 0
    And request-check-command: the output contains "check-request"
    And request-check-command: the command reference and the intentHelp text hold this output
    When request-check-command: I run "kogen intent --help"
    Then request-check-command: the output contains "check-request"
    And request-check-command: Zsh offers "check-request" beside "shape" after kogen intent
