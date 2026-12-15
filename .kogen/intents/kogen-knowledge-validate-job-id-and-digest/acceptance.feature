Feature: Validate knowledge job IDs and receipt digests

  Scenario: Reject invalid knowledge job IDs
    Then kogen-knowledge-validate-job-id-and-digest: each new Shape dispatch with the following JSON job IDs returns "invalid knowledge job or checkout"
      | id            |
      | ""            |
      | "."           |
      | ".."          |
      | "../escape"   |
      | "a/b"         |
      | "/escape"     |
      | "a\u005cb"    |
      | "a b"         |
      | " "           |
      | "a\u00a0b"    |
      | "a\u0009b"    |
      | "a\u007fb"    |

  Scenario: Reject malformed knowledge receipt digests
    Then kogen-knowledge-validate-job-id-and-digest: each matching Shape receipt with the following knowledge_sha256 values returns "knowledge receipt does not match the dispatch"
      | knowledge_sha256                                                 |
      | ZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZZ |
      | A123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef |
      | ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789ABCDEF0123456789 |
      | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcde  |
      | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0 |

  Scenario: Keep valid knowledge dispatch and receipt behavior
    Then kogen-knowledge-validate-job-id-and-digest: each following JSON job ID succeeds in Shape and its saved lowercase hexadecimal receipt restores the original request on a follow-up Shape
      | id             |
      | "job1"         |
      | "run-20261214" |
