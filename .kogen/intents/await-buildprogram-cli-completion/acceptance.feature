Feature: Await Build program CLI completion
  This feature checks that the shared Go test fixture waits for the real command to finish instead of cancelling it at a deadline.

  Scenario: The shared fixture awaits a slow child past the reduced deadline
    Given await-buildprogram-cli-completion: a private copy of the Go module with the fixture's four-minute deadline reduced to 300 milliseconds
    When await-buildprogram-cli-completion: the shared env.cli runs a controlled child that exits with status 3 after one second
    Then await-buildprogram-cli-completion: the controlled child completed with its own exit status 3 and its exact stdout
    And await-buildprogram-cli-completion: no tracked source other than the shared fixture file differs from HEAD

  Scenario: The pre-change cancelling helper fails the same control
    Given await-buildprogram-cli-completion: a private copy of the Go module holding a control that runs the pre-change helper with its four-minute deadline reduced to 300 milliseconds
    When await-buildprogram-cli-completion: the control runs the same controlled child
    Then await-buildprogram-cli-completion: the control fails with exit -1 instead of the child's status 3

  Scenario: A launch error still fails the fixture
    Given await-buildprogram-cli-completion: a private copy of the Go module with the fixture's four-minute deadline reduced to 300 milliseconds
    When await-buildprogram-cli-completion: the shared env.cli launches a program that does not exist
    Then await-buildprogram-cli-completion: the fixture fails the test with the launch error

  Scenario: TestKReviewVerdictStrandPinnedResume passes with its original assertions
    Given await-buildprogram-cli-completion: a private copy of the Go module with the fixture's four-minute deadline reduced to 300 milliseconds
    When await-buildprogram-cli-completion: the existing TestKReviewVerdictStrandPinnedResume runs through the shared env.cli
    Then await-buildprogram-cli-completion: TestKReviewVerdictStrandPinnedResume ran and passed
    And await-buildprogram-cli-completion: no tracked source other than the shared fixture file differs from HEAD
