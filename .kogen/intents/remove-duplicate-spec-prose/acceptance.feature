# model: none — this change removes duplicate specification markdown files and updates offline spec checker references without altering runtime state, order, or concurrency.

Feature: Remove duplicate spec/prose/ files in kogen

  Scenario: spec/prose directory is removed while canonical spec files remain
    When I inspect the kogen spec directory layout for remove-duplicate-spec-prose
    Then the spec/prose directory does not exist for remove-duplicate-spec-prose
    And spec/features, spec/quint, and spec/README.md remain present for remove-duplicate-spec-prose

  Scenario: spec/tools/check.mjs and spec/README.md no longer reference spec/prose
    When I run the offline spec checker script for remove-duplicate-spec-prose
    Then the offline spec checker exits with status 0 for remove-duplicate-spec-prose
    And spec/README.md and spec/tools/check.mjs contain no prose path references for remove-duplicate-spec-prose

  Scenario: spec/README.md stays a concise index and spec/check.sh passes cleanly
    When I run spec/check.sh for remove-duplicate-spec-prose
    Then spec/check.sh exits with status 0 for remove-duplicate-spec-prose
    And spec/README.md is at most 150 lines for remove-duplicate-spec-prose
    And spec/features/STEPS.md contains no broken prose link for remove-duplicate-spec-prose
