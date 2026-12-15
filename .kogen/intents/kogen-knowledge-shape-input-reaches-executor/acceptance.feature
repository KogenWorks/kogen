Feature: Prove approved artwork reaches the Shape executor
  This feature adds two credential-free, offline Go tests in cli/knowledge_shape_input_test.go.
  The first runs the real kogen intent shape entry point in an isolated temporary Git project with KOGEN_KNOWLEDGE_JOB naming a synthetic approved SVG. It checks that a local executor double's recorded input contains the Shape role marker and a reference that resolves to the exact SVG bytes.
  The second uses the same checker on recorded Shape input with only the artwork reference removed. The Shape phase file stays on disk, but the checker must reject the input for the missing reference.
  A passing no-op Go test is not evidence that either input check ran.

  Scenario: The CLI tests prove delivery and reject missing evidence
    Then kogen-knowledge-shape-input-reaches-executor: both new Go tests pass their recorded Shape input checks offline without credentials
