Feature: The specification index and model list are true
  This feature checks that spec/README.md lists what spec/ holds and that every model is verified.

  Scenario: The README lists every specification file and excludes no offered provider
    Then spec-index-and-model-list-are-true: "spec/README.md" does not contain "providers beyond"
    And spec-index-and-model-list-are-true: the "Out of scope" paragraph of "spec/README.md" names no provider listed in "docs/providers.md"
    And spec-index-and-model-list-are-true: "spec/README.md" has a described line for every ".feature" file in "spec/features"
    And spec-index-and-model-list-are-true: "spec/README.md" has a described line for every ".qnt" file in "spec/quint"

  Scenario: check.mjs names an empty file the README does not list
    Given spec-index-and-model-list-are-true: "node tools/check.mjs" exits 0 in a temporary copy of spec/
    Then spec-index-and-model-list-are-true: with an empty "features/unlisted-example.feature" added to a copy of spec/, check.mjs exits nonzero naming "unlisted-example.feature"
    And spec-index-and-model-list-are-true: with an empty "quint/unlisted_example.qnt" added to a copy of spec/, check.mjs exits nonzero naming "unlisted_example.qnt"

  Scenario Outline: check.mjs names a well-formed file the README does not list
    Given spec-index-and-model-list-are-true: "node tools/check.mjs" exits 0 in a temporary copy of spec/
    Then spec-index-and-model-list-are-true: with "<source>" copied to "<added>" in a copy of spec/, check.mjs exits nonzero naming "<name>"

    Examples:
      | source                       | added                          | name                  |
      | features/04-building.feature | features/unlisted-copy.feature | unlisted-copy.feature |
      | quint/stages.qnt             | quint/unlisted_copy.qnt        | unlisted_copy.qnt     |
      | quint/stages.qnt             | quint/control.qnt              | control.qnt           |

  Scenario: recovery.qnt has passing test runs and keeps its invariants
    Then spec-index-and-model-list-are-true: this command run in spec/ exits 0 printing passing tests:
      """
      node_modules/.bin/quint typecheck quint/recovery.qnt && node_modules/.bin/quint test --backend typescript quint/recovery.qnt --match Test --seed 1 --max-samples 50
      """
    And spec-index-and-model-list-are-true: "spec/quint/recovery.qnt" still defines these invariants:
      """
      val Preserved = Set("clean", "corrected", "approved", "building", "landed").contains(s.phase) implies (s.archived and s.archive == 1)
      val NoReapproval = Set("blocked", "preserved", "clean").contains(s.phase) implies (s.originalApproval and not(s.freshApproval) and not(s.committed))
      val SafeCommit = s.committed implies (s.freshApproval and s.green and s.reviewed and not(s.originalApproval))
      val Safety = Preserved and NoReapproval and SafeCommit
      """

  Scenario: stages.qnt has passing test runs and keeps its invariants
    Then spec-index-and-model-list-are-true: this command run in spec/ exits 0 printing passing tests:
      """
      node_modules/.bin/quint typecheck quint/stages.qnt && node_modules/.bin/quint test --backend typescript quint/stages.qnt --match Test --seed 1 --max-samples 50
      """
    And spec-index-and-model-list-are-true: "spec/quint/stages.qnt" still defines these invariants:
      """
      val Ordered = s.completed >= 0 and s.completed <= 2
      val WholeDelivery = s.commits == 0 or (s.completed == 2 and s.full == s.cand and s.reviewed == s.cand and s.phase == "landed")
      val NoPartialCommit = s.completed == 2 or s.commits == 0
      val SafeResume = s.intact or s.stopped
      val Safety = Ordered and WholeDelivery and NoPartialCommit and SafeResume
      """

  Scenario: check.sh verifies all five models and the README records their bounds
    When spec-index-and-model-list-are-true: I run "sh check.sh" in spec/
    Then spec-index-and-model-list-are-true: it exits 0 printing "spec checks: all ok"
    And spec-index-and-model-list-are-true: it prints passing typecheck and test, Safety simulation and non-vacuity lines for:
      | model           |
      | shaping.qnt     |
      | build.qnt       |
      | run_control.qnt |
      | recovery.qnt    |
      | stages.qnt      |
    And spec-index-and-model-list-are-true: the "Checking it" table of "spec/README.md" records the seed, samples and steps printed for:
      | model           |
      | shaping.qnt     |
      | build.qnt       |
      | run_control.qnt |
      | recovery.qnt    |
      | stages.qnt      |

  Scenario Outline: check.sh fails when the Safety of an added model is false
    Then spec-index-and-model-list-are-true: with "val Safety" set to "false" in "quint/<model>" of a copy of spec/, "sh check.sh" exits nonzero naming "<model>"

    Examples:
      | model        |
      | recovery.qnt |
      | stages.qnt   |
