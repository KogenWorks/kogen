Feature: Command tests wait for the command they run
  This feature runs the tests of cli/facts_test.go and cli/login_installed_test.go in a private copy
  of cli and docs, compiled with the race detector, where controlled faults make their commands slow
  or wrong. A slow command passes; a wrong command fails for its own reason.

  Background:
    Given command-tests-wait-for-the-command: a private copy of cli and docs is compiled with the race detector

  Scenario: A slow completion child is waited for
    When command-tests-wait-for-the-command: the completion test and its version before this change run while each child pauses for six seconds
    Then command-tests-wait-for-the-command: these tests pass:
      | test                                 |
      | TestRunCompletionDoesNotOpenPackages |
    And command-tests-wait-for-the-command: before this change these tests fail with:
      | test                                 | text           |
      | TestRunCompletionDoesNotOpenPackages | signal: killed |

  Scenario: Completion that opens a package file is reported and stopped
    When command-tests-wait-for-the-command: the completion test runs while completion loads the package rows for:
      | operations                  |
      | resume and resume-corrected |
      | resume-corrected            |
    Then command-tests-wait-for-the-command: every run of the completion test fails and says "a package file was opened"
    And command-tests-wait-for-the-command: no run left a child process running

  Scenario: A different candidate line is shown
    When command-tests-wait-for-the-command: the completion test runs while completion prints a different candidate line
    Then command-tests-wait-for-the-command: every run of the completion test fails and says "fixture interrupted changed"

  Scenario: A slow login is waited for
    When command-tests-wait-for-the-command: the login tests and their version before this change run while the first login with each HOME pauses for 16 seconds
    Then command-tests-wait-for-the-command: these tests pass:
      | test                                                                              |
      | TestInstalledKeyLoginUnderPipesAndATerminal/anthropic_piped_invalid_UTF-8         |
      | TestInstalledKeyLoginUnderPipesAndATerminal/anthropic_terminal                    |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_piped_invalid_UTF-8 |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_terminal            |
    And command-tests-wait-for-the-command: before this change these tests fail with:
      | test                                                                              | text                      |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_piped_invalid_UTF-8 | login timed out after 15s |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_terminal            | login never disabled echo |

  Scenario: A login that exits early is reported with its output
    When command-tests-wait-for-the-command: the login tests run while kogen provider login writes a marker line to stderr and exits at once
    Then command-tests-wait-for-the-command: these tests fail and each says "login exited early" and shows "marker: this login stopped at once":
      | test                                                                   |
      | TestInstalledKeyLoginUnderPipesAndATerminal/anthropic_terminal         |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_terminal |

  Scenario: Without a fault every test of both files keeps passing
    When command-tests-wait-for-the-command: the tests of both files run without a fault
    Then command-tests-wait-for-the-command: these tests pass:
      | test                                                                              |
      | TestContextValidation                                                             |
      | TestContextNeverOpensHistory                                                      |
      | TestOwnerRequiresMatchingLockAndBirth                                             |
      | TestOrderingAndOpaquePagination                                                   |
      | TestRunCompletionDoesNotOpenPackages                                              |
      | TestLocalReadProcess                                                              |
      | TestMalformedCatalogAndMissingSnapshotFields                                      |
      | TestInspectUnknownRunNamesNextCommand                                             |
      | TestProjectAnswersNameTheFolderThatIsNotAGitCheckout                              |
      | TestProjectAnswersNameAGitCheckoutWithoutProjectConfig                            |
      | TestProjectAnswersNameAMissingProjectFolder                                       |
      | TestProjectAnswersDocumentIsCurrent                                               |
      | TestReadCommandsNameOptionsAndPositionals                                         |
      | TestInspectAndPreflightNameMissingAndInvalid                                      |
      | TestListAndUsageNameLimitAndCursor                                                |
      | TestUsageNamesTheRefusedFilter                                                    |
      | TestResumeCompletionOffersOnlyResumableRunsInRunIDOrder                           |
      | TestInstalledKeyLoginUnderPipesAndATerminal                                       |
      | TestInstalledKeyLoginUnderPipesAndATerminal/anthropic_piped_invalid_UTF-8         |
      | TestInstalledKeyLoginUnderPipesAndATerminal/anthropic_terminal                    |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_piped_invalid_UTF-8 |
      | TestInstalledKeyLoginUnderPipesAndATerminal/openai-compatible_terminal            |
    And command-tests-wait-for-the-command: these files have their approved SHA-256:
      | file                                                         | sha256                                                           |
      | cli/facts.go                                                 | 33e76245f494f23434f5087d51205b2b2324856c328e9ca6d79caa26eff7d7ce |
      | test/suite.sh                                                | e729cbd2516749313d0b67f535304c09623693c822c589be70c0c8706244562a |
      | features/steps/completion-resume-candidate-filter__steps.js  | 27e461c2525ac95a3eb624cd529ed8360e6f168e4015ab41f0d7017d00919ca1 |
      | features/steps/kogen-checks-stall-kogen-builds__installed.js | 65941a3c04f1a6e094156ba12eda29197fb8f13b4983424cb81220ec437912f7 |
