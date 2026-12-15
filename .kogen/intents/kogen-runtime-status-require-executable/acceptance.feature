Feature: Report installed status only for an executable Claude Code runtime

  Scenario: A 0644 runtime is not installed
    Given kogen-runtime-status-require-executable: the isolated pinned runtime is a regular file with mode "0644"
    When kogen-runtime-status-require-executable: I run kogen provider list
    Then kogen-runtime-status-require-executable: the runtime status line is "claude-code runtime: Claude Code 2.1.318 not installed"

  Scenario: A 0755 runtime is installed
    Given kogen-runtime-status-require-executable: the isolated pinned runtime is a regular file with mode "0755"
    When kogen-runtime-status-require-executable: I run kogen provider list
    Then kogen-runtime-status-require-executable: the runtime status line is "claude-code runtime: Claude Code 2.1.318 installed (<path>)"

  Scenario: A 0700 runtime is installed
    Given kogen-runtime-status-require-executable: the isolated pinned runtime is a regular file with mode "0700"
    When kogen-runtime-status-require-executable: I run kogen provider list
    Then kogen-runtime-status-require-executable: the runtime status line is "claude-code runtime: Claude Code 2.1.318 installed (<path>)"

  Scenario: A missing runtime is not installed
    Given kogen-runtime-status-require-executable: the isolated pinned runtime path is missing
    When kogen-runtime-status-require-executable: I run kogen provider list
    Then kogen-runtime-status-require-executable: the runtime status line is "claude-code runtime: Claude Code 2.1.318 not installed"

  Scenario: A directory is not an installed runtime
    Given kogen-runtime-status-require-executable: the isolated pinned runtime path is a directory
    When kogen-runtime-status-require-executable: I run kogen provider list
    Then kogen-runtime-status-require-executable: the runtime status line is "claude-code runtime: Claude Code 2.1.318 not installed"
