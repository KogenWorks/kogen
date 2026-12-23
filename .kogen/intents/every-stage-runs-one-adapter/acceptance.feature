Feature: Shape, Build and Review run the claude-code adapter of kogen-executor
  This feature compiles the program's own package with a small driver laid over it and runs the scripted agent program. It uses no network and no sign-in.

  Scenario: The program holds one adapter and its models can receive images
    Given every-stage-runs-one-adapter: the program is compiled with the driver
    When every-stage-runs-one-adapter: the executors for claude-code are described
    Then every-stage-runs-one-adapter: the executor that externalExecutor returns is declared in the package "github.com/KogenAI/kogen-executor/executor/claudecode"
    And every-stage-runs-one-adapter: each route reports Images true in Capabilities and through For in each role:
      | route             | Capabilities | shape | build | review |
      | externalExecutor  | true         | true  | true  | true   |
      | receipts.external | true         | true  | true  | true   |

  Scenario: The program is built without the copy
    Then every-stage-runs-one-adapter: the claudecode packages that go list -deps names for the program are exactly:
      | github.com/KogenAI/kogen-executor/executor/claudecode |

  Scenario Outline: A <role> round succeeds with the permission mode of kogen-executor
    Given every-stage-runs-one-adapter: the program is compiled with the driver
    When every-stage-runs-one-adapter: the "<role>" role runs one round with the scripted agent program
    Then every-stage-runs-one-adapter: the round succeeds
    And every-stage-runs-one-adapter: its recorded arguments hold "--permission-mode" followed by "bypassPermissions"

    Examples:
      | role   |
      | shape  |
      | build  |
      | review |

  Scenario: A completed tool call of a Build round has its elapsed time
    Given every-stage-runs-one-adapter: the program is compiled with the driver
    When every-stage-runs-one-adapter: the "build" role runs one round with the scripted agent program
    Then every-stage-runs-one-adapter: the round succeeds
    And every-stage-runs-one-adapter: its one executor_tool event has a whole number in "elapsed_ms"

  Scenario Outline: A <role> start keeps the daily check
    Given every-stage-runs-one-adapter: the program is compiled with the driver
    When every-stage-runs-one-adapter: the "<role>" role starts with a harness.json that is 25 hours old
    Then every-stage-runs-one-adapter: the loopback origin has received exactly 1 request, each "GET /latest"
    When every-stage-runs-one-adapter: the "<role>" role starts with a harness.json that is 23 hours old
    Then every-stage-runs-one-adapter: the loopback origin has received exactly 0 requests, each "GET /latest"

    Examples:
      | role   |
      | shape  |
      | build  |
      | review |

  Scenario: A result says pinned when the start event names no source
    Given every-stage-runs-one-adapter: the program is compiled with the driver
    When every-stage-runs-one-adapter: a Build starts with this executor_started event and its result is stamped:
      """
      {"event":"executor_started","claude_code_version":"2.1.318 (Claude Code)"}
      """
    Then every-stage-runs-one-adapter: the result says claude_code_version "2.1.318" and claude_code_source "pinned"
    When every-stage-runs-one-adapter: a Build starts with this executor_started event and its result is stamped:
      """
      {"event":"executor_started","claude_code_version":"2.1.319 (Claude Code)","claude_code_source":"updated"}
      """
    Then every-stage-runs-one-adapter: the result says claude_code_version "2.1.319" and claude_code_source "updated"

  Scenario: The scripted agent program reports the permission mode it was started with
    When every-stage-runs-one-adapter: the scripted agent program runs with --permission-mode "acceptEdits"
    Then every-stage-runs-one-adapter: it reports "acceptEdits" in its init event and in its hook input
    When every-stage-runs-one-adapter: the scripted agent program runs with --permission-mode "bypassPermissions"
    Then every-stage-runs-one-adapter: it reports "bypassPermissions" in its init event and in its hook input

  Scenario: The specification says where the adapter lives and how its models see images
    Then every-stage-runs-one-adapter: the line of "spec/reference/executor-contract.md" that starts with "| `images` |" contains:
      | all three roles |
      | Read            |
      | Kogen-custodied |
    And every-stage-runs-one-adapter: the line of "spec/reference/executor-contract.md" that starts with "| `claude-code` |" contains:
      | github.com/KogenAI/kogen-executor/executor/claudecode |
    And every-stage-runs-one-adapter: the line of "spec/reference/executor-contract.md" that starts with "Claude Code (all three roles)" contains:
      | Read                         |
      | Kogen-custodied typed images |
    And every-stage-runs-one-adapter: the line of "spec/reference/configuration-details.md" that starts with "**Delivery status.**" contains:
      | Read                         |
      | Kogen-custodied typed images |
