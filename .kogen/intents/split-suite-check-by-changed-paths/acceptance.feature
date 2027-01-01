# model: none — one suite run selects its layers from the paths changed before it starts; no state, order or concurrency is added
# Acceptance 2, "Mean kogen:suite wall time for scoped changes drops significantly", cannot be run here: it is a mean over
# real Build runs on the owner's hosts. The scenarios check what it rests on, that a scoped run starts fewer layers and packages.
Feature: The suite runs what the changed paths map to

  Background:
    Given split-suite: a committed scratch repository with the maintained suite

  Scenario Outline: Changing a single package runs only its mapped sub-check
    Given split-suite: the file "<file>" is changed
    When split-suite: the suite is run
    Then split-suite: the suite exits with status 0
    And split-suite: Go tests ran for "<packages>"
    And split-suite: the other layers that ran are "<layers>"

    Examples:
      | file                          | packages      | layers     |
      | cli/buildprogram/build_test.go | ./buildprogram |            |
      | cli/readiness/readiness.go    | . ./readiness | acceptance |
      | cli/lone/lone.go              | ./lone        |            |
      | spec/README.md                | .             | spec       |

  Scenario: New Intent and step files do not widen a single package change
    Given split-suite: the file "cli/lone/lone.go" is changed
    And split-suite: the file ".kogen/intents/some-change/acceptance.feature" is changed
    And split-suite: the file "features/steps/some-change__steps.js" is changed
    When split-suite: the suite is run
    Then split-suite: the suite exits with status 0
    And split-suite: Go tests ran for "./lone"
    And split-suite: the other layers that ran are ""

  Scenario: A failing mapped sub-check fails the suite
    Given split-suite: the file "cli/lone/lone.go" is changed
    And split-suite: Go tests fail
    When split-suite: the suite is run
    Then split-suite: the suite exits with status 1

  Scenario Outline: The full suite stays intact
    Given split-suite: the file "<file>" is changed
    And split-suite: the requested suite scope is "<scope>"
    When split-suite: the suite is run
    Then split-suite: the suite exits with status 0
    And split-suite: Go tests ran for "./..."
    And split-suite: the other layers that ran are "acceptance live-journey live-verify spec"

    Examples:
      | file             | scope |
      | cli/lone/lone.go | full  |
      | cli/go.mod       |       |
      | packaging/new.sh |       |

  Scenario: A clean checkout, as at release qualification, runs the full suite
    When split-suite: the suite is run
    Then split-suite: the suite exits with status 0
    And split-suite: Go tests ran for "./..."
    And split-suite: the other layers that ran are "acceptance live-journey live-verify spec"
