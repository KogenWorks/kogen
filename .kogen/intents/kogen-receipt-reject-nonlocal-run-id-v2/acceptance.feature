Feature: Restrict Claude Code receipt stamping to local run IDs

  Scenario: Invalid run IDs are ignored and a valid run is stamped
    Then kogen-receipt-reject-nonlocal-run-id-v2: stamping the following ignored IDs leaves out-of-scope receipts unchanged and stamps "run-1" with claude_code_version "2.1.318" and claude_code_source "pinned"
      | JSON run ID    |
      | ""             |
      | "."            |
      | ".."           |
      | "../outside"   |
      | "/abs"         |
      | "nested/run"   |
