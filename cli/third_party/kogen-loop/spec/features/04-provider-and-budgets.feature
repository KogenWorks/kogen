Feature: Provider transport, credentials, and budgets

  @PRV-1
  Scenario: Session requirement, test seams, origin-bound keys, and managed access snapshots
    Given an isolated provider workspace
    When I check nil sessions, invalid test seams, openai-compatible and messages-compatible origin binding, and ChatGPT managed_access snapshots
    Then nil sessions fail with validation/missing_session and non-loopback seams fail with environment/invalid_test_seam
    And openai-compatible allows keyless loopback HTTP, refuses keyless non-loopback HTTP, and sends saved keys only to their saved HTTPS origin
    And messages-compatible requires base_url, refuses KOGEN_PROVIDER_URL, and requires its own origin-bound HTTPS key
    And managed_access rejects invalid schemas and refuses expired, regressed, and 401 snapshots without writing, locking, or calling OAuth before resuming on a newer snapshot

  @PRV-2
  Scenario: Stage RequestBudget validation, ordering, persistence non-refund, and wire output caps
    Given an isolated provider workspace
    When I test RequestBudget construction, check order, persist failure, and MaxOutputTokens across Messages, Chat Completions, and Responses
    Then invalid RequestBudget limits fail with validation/invalid_request_budget
    And Respond enforces context, deadline, encoded MaxInputBytes, and MaxRequests in order without reserving on refusal and keeps the reservation on persist failure
    And MaxOutputTokens caps Messages and Chat Completions with length retry while Responses refuses it with provider/unsupported_capability

  @PRV-3
  Scenario: Named ToolChoice, RequireTool, and strict tool schema validation
    Given an isolated provider workspace
    When I inspect SupportsToolChoice and Render with ToolChoice, RequireTool, and strict tool schemas across wires
    Then SupportsToolChoice and Render allow forced tools on Responses and Chat Completions and refuse them on adaptive-thinking Messages
    And valid strict schemas pass on Responses and Chat Completions while missing required properties or open objects fail naming tool and property
    And Messages omits strict validation and strict keys

  @PRV-4
  Scenario: ResponseBudget bounds, Retry-After handling, and 131072-byte visible output limit
    Given an isolated provider workspace
    When I test ResponseBudget bounds, HTTP 429/503 Retry-After waits, and streaming visible vs reasoning output deltas
    Then ResponseBudget outside 0 or 1s..30m fails with provider/refused before credentials or transport
    And usable Retry-After up to 60s overrides the backoff schedule while Retry-After above 60s fails immediately with provider/unavailable
    And visible output above 131072 bytes aborts attempts with end_reason output_limit and fails after 3 attempts while reasoning deltas above 131072 bytes succeed

  @PRV-5
  Scenario: Documentation 8 MiB body cap, completeness classification, and ranged reads
    Given an isolated provider workspace
    When I fetch complete, exact-cap, over-cap, chunked-cap, plain truncated, and ranged offset/find documentation pages
    Then body_completeness reports complete below or matching 8388608, capped above 8388608 without reading past the cap, and unknown for chunked 8388608
    And plain fetches report body_total and next_offset within 16384 JSON bytes without body_offset
    And ranged fetches prefer Markdown ATX headings, keep original byte coordinates, and report not_found with untrusted true when find misses
