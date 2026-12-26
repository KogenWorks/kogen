Feature: CLI and process protocol

  @CLI-1
  Scenario: CLI help, version, capabilities, and usage refusals
    Given an isolated kogen-loop workspace
    When I check CLI help, capabilities, version, and invalid command invocations
    Then help exits 0 with the usage line on stdout
    And capabilities --json works offline and reports the v1 providers, tools, and flags
    And version exits 0 matching the capabilities version label
    And invalid subcommands exit 2 with usage on stderr and empty stdout
    And invalid run flag combinations emit loop/invalid_task and exit 2

  @CLI-2
  Scenario: Strict task decoding, validation, and capability refusals
    Given an isolated kogen-loop workspace with a fake provider
    When I submit invalid, foreign-protocol, and unsupported-capability tasks to kogen-loop run
    Then every rejected task exits 2 with the expected loop error reason and session.ended
    And the fake provider received zero requests

  @CLI-3
  Scenario: Verified run event stream, timing, envelope guard, and secret safety
    Given an isolated kogen-loop workspace with a fake provider
    When I run a two-turn task whose goal passes after a tool call
    Then stdout emits a gapless RFC 3339 UTC kogen-loop/v1 event stream ending with session.ended exit 0
    And every turn emits turn.timing with non-negative timing fields and response carries model_ms
    And ChatGPT tokens and Anthropic API keys never appear in emitted events on completed runs or 4xx refusals
    And api.Event marshaling refuses fields colliding with envelope keys

  @CLI-4
  Scenario: Session transcript persistence, resume, and mismatch refusal
    Given an isolated kogen-loop workspace with a fake provider
    When I persist a completed session round, resume it, test mismatch refusals, and run a failing round
    Then the session directory is 0700 and session.json is 0600
    And the resumed round keeps the same session_id with resumed true and sends the feedback prompt
    And missing, oversized, role-mismatched, instructions-mismatched, and tool-mismatched resumes fail with loop/session_mismatch exit 2 and zero provider requests
    And a failed round exits 1 without altering the prior session.json bytes

  @CLI-5
  Scenario: Round deadline expires with loop/deadline
    Given an isolated kogen-loop workspace with a hanging fake provider
    When I run a task with deadline_seconds 1
    Then the CLI exits 1 with loop/deadline and session.ended status failed

  @CLI-5
  Scenario: SIGINT terminates active shell process group and reports interrupted
    Given an isolated kogen-loop workspace with a fake provider
    When I interrupt a running shell child with SIGINT
    Then the CLI exits 130 with session.ended status interrupted and the child process is gone
