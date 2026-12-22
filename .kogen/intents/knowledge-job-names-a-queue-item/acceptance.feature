Feature: Name a Studio queue item in a knowledge job
  This feature verifies that the knowledge job accepts an optional queue_item field, validates it like id, requires Studio product settings, forwards it to the coordinator for Shape and Build, and preserves existing job and unknown-field checks.

  Scenario: Prepare Shape knowledge from a queue item
    Then knowledge-job-names-a-queue-item: prepareKnowledge for shape with queue_item "item-7" against a local httptest stand-in server succeeds and writes ".kogen/local/knowledge/cited/home.png" with the stand-in bytes

  Scenario: Reject invalid queue_item values without writing knowledge
    Then knowledge-job-names-a-queue-item: prepareKnowledge for shape with the following invalid JSON queue_item values returns "invalid knowledge job or checkout" and writes no knowledge files
      | queue_item    |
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

  Scenario: Reject queue_item without product
    Then knowledge-job-names-a-queue-item: prepareKnowledge for shape with queue_item "item-7" and no product is refused and writes no knowledge files

  Scenario: Preserve approved queue item knowledge on Build and reject changed stand-in bytes
    Then knowledge-job-names-a-queue-item: after approval prepareKnowledge for build with queue_item "item-7" succeeds with unchanged ".kogen/local/knowledge/cited/home.png" and refuses when the stand-in serves different picture bytes

  Scenario: Keep jobs without queue_item working and still reject unknown fields
    Then knowledge-job-names-a-queue-item: prepareKnowledge accepts a job without queue_item and rejects a job with an unknown field "unexpected_field"

  Scenario: Document queue_item in configuration docs
    Then knowledge-job-names-a-queue-item: "docs/configuration.md" documents "queue_item" in the dispatcher knowledge job description
