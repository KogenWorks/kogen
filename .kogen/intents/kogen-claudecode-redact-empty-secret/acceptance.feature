Feature: Redact Claude Code output without corrupting it

  Scenario: Empty secret leaves output unchanged
    Then kogen-claudecode-redact-empty-secret: redacting secret "" with marker "[redacted]" writes "plain" after these chunks are written and flushed
      | plain |

  Scenario: Repeated secrets are redacted across writes
    Then kogen-claudecode-redact-empty-secret: redacting secret "token" with marker "[redacted]" writes "[redacted] beginning [redacted] [redacted] tail" after these chunks are written and flushed
      | token beginning token to |
      | ken tail                 |

  Scenario: Inserted marker bytes are not redacted again
    Then kogen-claudecode-redact-empty-secret: redacting secret "]x" with marker "[redacted]" writes "[redacted]x" after these chunks are written and flushed
      | ]x |
      | x  |
