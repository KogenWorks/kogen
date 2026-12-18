Feature: Skip stage result files for short invalid slugs
  This feature exercises the built kogen CLI for shape, approve, and build with invalid short slugs and valid slugs.
  Reproduced on f29b762e with kogen intent approve ab --project $T/proj: stdout printed
  "intent/invalid_slug: Invalid slug: minimum length is 3 characters. Suggestion: abx (not accepted automatically)."
  with exit 2, yet .kogen/local/results/ab/approve.json was created.

  Scenario: Two-character invalid slug writes no stage result file
    Given kogen-result-skip-short-invalid-slug: the kogen CLI built from the current sources and a temporary project folder
    When kogen-result-skip-short-invalid-slug: I run approve, build, and shape for invalid slug "ab"
    Then kogen-result-skip-short-invalid-slug: every run exits 2 with stdout "intent/invalid_slug: Invalid slug: minimum length is 3 characters. Suggestion: abx (not accepted automatically)."
    Then kogen-result-skip-short-invalid-slug: no result directory or file exists for slug "ab"

  Scenario: One-character invalid slug writes no stage result file
    Given kogen-result-skip-short-invalid-slug: the kogen CLI built from the current sources and a temporary project folder
    When kogen-result-skip-short-invalid-slug: I run approve, build, and shape for invalid slug "a"
    Then kogen-result-skip-short-invalid-slug: every run exits 2 with stdout "intent/invalid_slug: Invalid slug: minimum length is 3 characters. Suggestion: axx (not accepted automatically)."
    Then kogen-result-skip-short-invalid-slug: no result directory or file exists for slug "a"

  Scenario: Valid slugs write stage results while invalid slugs do not
    Given kogen-result-skip-short-invalid-slug: the kogen CLI built from the current sources and a temporary project folder
    When kogen-result-skip-short-invalid-slug: I run approve, build, and shape for valid slugs "abc" and "valid-slug" and invalid slugs "a--b" and "ab"
    Then kogen-result-skip-short-invalid-slug: stage result files exist for valid slugs "abc" and "valid-slug"
    Then kogen-result-skip-short-invalid-slug: no result directory or file exists for invalid slugs "a--b" and "ab"
