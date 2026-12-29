Feature: Accept kogen-setup fbb2212d in tests and living spec
  This feature verifies that the test helpers, setup feature scenarios, and living specification accept both the pinned kogen-setup and fbb2212d.

  Scenario: Fake node helper reports v24.0.0 for --version and preserves report behavior
    Given release-held-kogen-setup-fbb2212d: the checkout contains "cli/consumes/kogen-setup/helper_test.go"
    Then release-held-kogen-setup-fbb2212d: the shell check "grep -qF 'echo v24.0.0' cli/consumes/kogen-setup/helper_test.go" succeeds
    And release-held-kogen-setup-fbb2212d: the fake node helper in "cli/consumes/kogen-setup/helper_test.go" handles "--version" with "v24.0.0" and keeps writing "$KOGEN_ACCEPTANCE_REPORT"

  Scenario: Setup feature accepts both pinned and fbb2212d kogen-setup outputs
    Given release-held-kogen-setup-fbb2212d: the checkout contains "spec/features/01-project-setup.feature"
    Then release-held-kogen-setup-fbb2212d: the shell check "! grep -qF 'stdout contains \"Acceptance: not configured: the runner check failed with status 1\"' spec/features/01-project-setup.feature" succeeds
    And release-held-kogen-setup-fbb2212d: scenario "An existing runner that does not start is reported and acceptance stays unset" in "spec/features/01-project-setup.feature" has only the matching stdout step after "kogen init"
    And release-held-kogen-setup-fbb2212d: scenario "In a repository without commits, init makes the first commit" in "spec/features/01-project-setup.feature" uses the required stdout contains steps and keeps the commit message step

  Scenario: Uncommitted configuration step writes an acceptance runner without changing initTemplate
    Given release-held-kogen-setup-fbb2212d: the checkout contains "test/acceptance/support/handlers.js"
    Then release-held-kogen-setup-fbb2212d: invoking the uncommitted configuration step in "test/acceptance/support/handlers.js" writes an acceptance runner with run "true" and steps_dir "features/steps" while keeping initTemplate unchanged

  Scenario: Living spec documents kogen-setup fbb2212d behavior
    Given release-held-kogen-setup-fbb2212d: the checkout contains "spec/prose/01-project-setup.md"
    Then release-held-kogen-setup-fbb2212d: the shell check "grep -qF 'environment/acceptance_unavailable' spec/prose/01-project-setup.md" succeeds
    And release-held-kogen-setup-fbb2212d: "spec/prose/01-project-setup.md" documents fbb2212d behavior in SET-2, SET-3, and SET-13
