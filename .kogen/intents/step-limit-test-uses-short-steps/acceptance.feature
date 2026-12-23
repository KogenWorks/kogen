Feature: The step limit test uses short steps
  This feature runs the two deadline tests of cli/approve_deadline_test.go in a private copy of cli,
  compiled with the race detector, where one controlled fault at a time delays a step or breaks the
  rule. The fixtures only sleep: nothing creates processor load and no check asserts how fast a test ends.

  Background:
    Given step-limit-test-uses-short-steps: the deadline tests run in a private copy of cli compiled with the race detector

  Scenario: A step that a busy host delays stays within its own limit
    When step-limit-test-uses-short-steps: setup-1 gets five extra seconds before its work
    Then step-limit-test-uses-short-steps: TestApproveDeadlineSplitCLI runs exactly once and passes
    And step-limit-test-uses-short-steps: the version of the test before this change fails with "step_timeout"

  Scenario: Many short waits outlast one limit
    When step-limit-test-uses-short-steps: the limit and the waits of each step are recorded
    Then step-limit-test-uses-short-steps: each step itself waits at most one tenth of its limit
    And step-limit-test-uses-short-steps: the waits of all steps add up to more than one limit
    And step-limit-test-uses-short-steps: the step limit is 120 seconds in the product and 10 seconds in the test binary

  Scenario: The test still fails for the defects it exists to catch
    Then step-limit-test-uses-short-steps: TestApproveDeadlineSplitCLI fails for its own reason under each fault:
      | fault                            | text           |
      | one limit is shared by all steps | step_timeout   |
      | the steps run again              | want once each |
      | the card stays within the limit  | the card took  |

  Scenario: Without a fault both deadline tests pass
    When step-limit-test-uses-short-steps: no fault is added
    Then step-limit-test-uses-short-steps: TestApproveDeadlineSplitCLI runs exactly once and passes
    And step-limit-test-uses-short-steps: TestApproveDeadlineHungCLI runs exactly once and passes
    And step-limit-test-uses-short-steps: test/suite.sh has its approved SHA-256 e729cbd2516749313d0b67f535304c09623693c822c589be70c0c8706244562a
