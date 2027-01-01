# model: none — one hook decides what a single commit holds; there is no state, order or concurrency to model
# Acceptance 3 "Existing tests pass" is not a scenario: the configured checks run the existing tests.
Feature: Exclude .kogen/intents from code commits

  Scenario: Acceptance 1 - kogen init on an empty repository keeps Intents out of later commits
    Given exclude-intents: an empty Git repository
    When exclude-intents: the user runs kogen init
    And exclude-intents: the user writes an Intent and a source file and commits everything
    Then exclude-intents: the new commit holds only the source file
    And exclude-intents: the Intent file is still in the checkout and uncommitted

  Scenario: Acceptance 2 - running kogen init again updates a project so code commits leave Intents out
    Given exclude-intents: a Git repository already configured for Kogen
    When exclude-intents: the user runs kogen init
    And exclude-intents: the user writes an Intent and a source file and commits everything
    Then exclude-intents: the new commit holds only the source file
    And exclude-intents: the Intent file is still in the checkout and uncommitted

  Scenario: Acceptance 3 - a new check that committing all changes with -a leaves a staged Intent out
    Given exclude-intents: a Git repository already configured for Kogen
    When exclude-intents: the user runs kogen init
    And exclude-intents: the user stages an Intent and commits a changed source file with "git commit -a"
    Then exclude-intents: the new commit holds only the source file
