Feature: The acceptance that tests only the unused adapter copy is retired
  This feature reads the checkout and compiles small Go commands and tests. It uses no network, no model and no sign-in.

  Scenario: The 22 named Intents have no acceptance left
    Then copied-adapter-checks-are-retired: these Intents have no acceptance.feature, and nothing under features/steps begins with their slug and two underscores:
      | kogen-claudecode-redact-attached-headers      |
      | kogen-claudecode-redact-dotted-assignments    |
      | kogen-claudecode-redact-empty-secret          |
      | kogen-redact-dotted-secret-names              |
      | kogen-redact-user-and-proxy-flags             |
      | claude-setup-token-output-contract            |
      | claude-setup-token-parser-tests               |
      | kogen-setup-token-ansi-escapes                |
      | kogen-setup-token-two-byte-esc-v2             |
      | claude-runtime-unsupported-platform-test      |
      | claude-version-helper-contract-tests          |
      | future-harness-check-is-due                   |
      | kogen-claudecode-update-utf8-truncate         |
      | malformed-harness-read-tests                  |
      | bounded-stderr-persistence-tests              |
      | claudecode-transcript-pruning-tests           |
      | first-prompt-size-contract                    |
      | kogen-hook-dangling-link-real-parent          |
      | simplify-kogen                                |
      | claude-runtime-use-snapshot-tests             |
      | kogen-publish-claude-code-receipts-atomically |
      | k-consumes-executor-runtime-checks            |

  Scenario: The later Intent that tests the copy has no acceptance left
    Then copied-adapter-checks-are-retired: these Intents have no acceptance.feature, and nothing under features/steps begins with their slug and two underscores:
      | shipped-adapter-ignores-startup-events |

  Scenario: The kept driver imports the adapter of kogen-executor
    When copied-adapter-checks-are-retired: "features/steps/active-runtime-must-be-executable__driver/main.go" is compiled as a command inside cli
    Then copied-adapter-checks-are-retired: the compilation succeeds
    And copied-adapter-checks-are-retired: its import list names "github.com/KogenAI/kogen-executor/executor/claudecode" and not "kogen/internal/claudecode"

  Scenario Outline: The kept driver answers the <answer> version for an executable of mode <mode>
    When copied-adapter-checks-are-retired: "features/steps/active-runtime-must-be-executable__driver/main.go" is compiled as a command inside cli
    And copied-adapter-checks-are-retired: it runs for a made-up home whose adopted version is "2.1.319" and whose executable has mode "<mode>"
    Then copied-adapter-checks-are-retired: it answers the <answer> version and its path

    Examples:
      | mode | answer   |
      | 0755 | adopted  |
      | 0644 | compiled |

  Scenario Outline: The receipt tests notice a failed write that <damage>
    Given copied-adapter-checks-are-retired: the tests of cli/receipt_test.go pass with cli/receipt.go as it is
    When copied-adapter-checks-are-retired: they run with a publishClaudeCodeReceipt that, when the write fails, <damage>
    Then copied-adapter-checks-are-retired: at least one of them fails

    Examples:
      | damage                              |
      | leaves a partly written result file |
      | leaves its temporary file           |
