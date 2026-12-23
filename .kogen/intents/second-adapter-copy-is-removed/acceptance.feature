Feature: The unused adapter copy is gone and a new copy is noticed
  This feature reads the checkout and runs small Go tests, also in a temporary copy of cli. It uses no network, no model and no sign-in.

  Scenario: The adapter copy is gone
    Then second-adapter-copy-is-removed: the folder "cli/internal/claudecode" does not exist
    And second-adapter-copy-is-removed: go list ./... in cli names "kogen/readiness" and no package whose path ends in "internal/claudecode"

  Scenario: The check passes on the tree
    When second-adapter-copy-is-removed: the Go tests that this change adds to cli run in the checkout
    Then second-adapter-copy-is-removed: there is at least one and all of them pass

  Scenario Outline: The check fails for <addition>
    Given second-adapter-copy-is-removed: a copy of cli without "internal/claudecode" and with <addition>
    When second-adapter-copy-is-removed: the Go tests that this change adds to cli run in the copy
    Then second-adapter-copy-is-removed: at least one of them fails and names "<file>"

    Examples:
      | addition                                                          | file              |
      | a new package whose type declares Describe and Start              | madeup_adapter.go |
      | a file of the main package whose type declares Describe and Start | madeup_adapter.go |
      | a new package whose type declares Describe and Start in two files | madeup_start.go   |

  Scenario Outline: The check passes for <addition>
    Given second-adapter-copy-is-removed: a copy of cli without "internal/claudecode" and with <addition>
    When second-adapter-copy-is-removed: the Go tests that this change adds to cli run in the copy
    Then second-adapter-copy-is-removed: there is at least one and all of them pass

    Examples:
      | addition                                                           |
      | a new package whose type wraps an Executor and declares only Start |
      | a new package where one type declares Describe and another Start   |
      | a test file whose type declares Describe and Start                 |
      | a package under third_party whose type declares Describe and Start |
