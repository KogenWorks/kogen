Feature: Redact dotted secret-pair assignments
  Scenario: Redact secret assignments without changing non-secret assignments
    Then kogen-claudecode-redact-dotted-assignments: assignment command summaries match exactly
      | input                                  | summary                               |
      | api.key=secret123456                   | api.key=[redacted]                    |
      | access.key=secret123456                | access.key=[redacted]                 |
      | private.key=secret123456               | private.key=[redacted]                |
      | auth.signing.key=secret123456          | auth.signing.key=[redacted]           |
      | --set=api.key=secret123456             | --set=api.key=[redacted]              |
      | api.key.path=/tmp/key                  | api.key.path=/tmp/key                 |
      | api.version=2                          | api.version=2                         |
