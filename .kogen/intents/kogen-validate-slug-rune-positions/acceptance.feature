Feature: Report slug diagnostics in Unicode runes
  The descriptions below record the old output for reproduction only. The steps assert its replacement.

  Scenario: Two non-ASCII runes are too short
    The unfixed validateSlug("éé") returned the message below without the required minimum-length diagnostic:
    Invalid slug: invalid character 'é' at position 1; invalid character 'é' at position 3. Suggestion: xxx (not accepted automatically).

    When kogen-validate-slug-rune-positions: I shape the slug "éé" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/invalid_slug: Invalid slug: minimum length is 3 characters; invalid character 'é' at position 1; invalid character 'é' at position 2. Suggestion: xxx (not accepted automatically).
      """

  Scenario: A trailing dash follows a multibyte rune
    The unfixed validateSlug("aé-") reported: invalid character 'é' at position 2; trailing dash at position 4.

    When kogen-validate-slug-rune-positions: I shape the slug "aé-" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/invalid_slug: Invalid slug: invalid character 'é' at position 2; trailing dash at position 3. Suggestion: axx (not accepted automatically).
      """

  Scenario: A repeated dash follows a multibyte rune
    The unfixed validateSlug("aé--b") reported: invalid character 'é' at position 2; double dash at position 5.

    When kogen-validate-slug-rune-positions: I shape the slug "aé--b" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/invalid_slug: Invalid slug: invalid character 'é' at position 2; double dash at position 4. Suggestion: a-b (not accepted automatically).
      """

  Scenario: Uppercase and invalid characters follow a multibyte rune
    When kogen-validate-slug-rune-positions: I shape the slug "éA_" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/invalid_slug: Invalid slug: invalid character 'é' at position 1; uppercase 'A' at position 2; invalid character '_' at position 3. Suggestion: axx (not accepted automatically).
      """

  Scenario Outline: Invalid ASCII slugs retain their diagnostics and suggestions
    When kogen-validate-slug-rune-positions: I shape the slug "<slug>" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/invalid_slug: Invalid slug: <problems>. Suggestion: <suggestion> (not accepted automatically).
      """

    Examples:
      | slug           | problems                                                                               | suggestion    |
      |                | minimum length is 3 characters                                                         | xxx           |
      | ab             | minimum length is 3 characters                                                         | abx           |
      | Bad_slug--name | uppercase 'B' at position 1; invalid character '_' at position 4; double dash at position 10 | bad-slug-name |
      | -abc-          | leading dash at position 1; trailing dash at position 5                                | abc           |
      | A_             | minimum length is 3 characters; uppercase 'A' at position 1; invalid character '_' at position 2 | axx      |
      | a/b.c          | invalid character '/' at position 2; invalid character '.' at position 4               | a-b-c         |

  Scenario: An ASCII slug at the minimum length passes slug validation
    When kogen-validate-slug-rune-positions: I shape the slug "abc" with empty stdin
    Then kogen-validate-slug-rune-positions: the command exits with 2 and its only output is:
      """
      intent/request_unavailable: stdin: empty
      """
