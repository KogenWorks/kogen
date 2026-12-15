Feature: Remove unused Claude Code download overrides

  Scenario: The adapter no longer holds or exposes the unused overrides
    Then simplify-kogen: the Claude Code adapter has no unused download or sync overrides

  Scenario: Downloads use the existing fixed timing policy
    Then simplify-kogen: the header and idle timeouts are 30 seconds and the base retry delay is 100 milliseconds across at most 3 attempts

  Scenario: Installation still syncs files without an override
    Then simplify-kogen: installation flushes use native file sync without dispatch
