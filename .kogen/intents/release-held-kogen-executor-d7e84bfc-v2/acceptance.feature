Feature: Accept lean Claude build sessions in tests
  This feature verifies that the repository tests accept both the pinned
  kogen-executor framing and the lean d7e84bfc5224 --system-prompt framing
  without modifying protected files.

  Scenario: TestClaudeAdvisoryTargets accepts lean --system-prompt framing and preserves legacy framing checks
    Given release-held-kogen-executor-d7e84bfc-v2: the repository checkout is ready
    Then release-held-kogen-executor-d7e84bfc-v2: file "cli/claude_limits_test.go" contains literal "--system-prompt"
    And release-held-kogen-executor-d7e84bfc-v2: "TestClaudeAdvisoryTargets" passes on the pinned executor
    And release-held-kogen-executor-d7e84bfc-v2: "TestClaudeAdvisoryTargets/build" passes when round 1 passes role framing in "--system-prompt" without framing in "prompt-1.txt"
    And release-held-kogen-executor-d7e84bfc-v2: "TestClaudeAdvisoryTargets/build" fails when round 1 passes wrong framing in "--system-prompt"
    And release-held-kogen-executor-d7e84bfc-v2: "TestClaudeAdvisoryTargets/build" fails when round 1 uses "--append-system-prompt" without framing in "prompt-1.txt"

  Scenario: Full lineup feature and STEPS.md declare the instructed step and pass spec check
    Given release-held-kogen-executor-d7e84bfc-v2: the repository checkout is ready
    Then release-held-kogen-executor-d7e84bfc-v2: "spec/features/claude-code-full-lineup.feature" uses the instructed step for "Do not edit the protected paths"
    And release-held-kogen-executor-d7e84bfc-v2: "spec/features/STEPS.md" lists the instructed pattern directly after the prompt containing pattern
    And release-held-kogen-executor-d7e84bfc-v2: the spec check passes

  Scenario: Executor steps accept instructed text in --system-prompt or prompt and reject when absent
    Given release-held-kogen-executor-d7e84bfc-v2: the repository checkout is ready
    Then release-held-kogen-executor-d7e84bfc-v2: the instructed step passes when the text is only in "--system-prompt"
    And release-held-kogen-executor-d7e84bfc-v2: the instructed step passes when the text is only in the prompt
    And release-held-kogen-executor-d7e84bfc-v2: the instructed step fails when the text is in neither "--system-prompt" nor the prompt
