Feature: Kogen says how to write a request

  This feature lets an agent that has only Kogen learn how to write a request.

  Scenario: The intent shape help states what a request contains
    Given help-states-request-shape: the kogen program is built from this checkout
    When help-states-request-shape: I run "kogen intent shape --help"
    Then help-states-request-shape: it exits with status 0
    And help-states-request-shape: the page has this line:
      """
      Arguments: slug: Intent name; file: request, answers or correction, or - for stdin. A request states Problem, Need (including what stays unchanged) and numbered Acceptance checks that fail today.
      """
    And help-states-request-shape: the other 26 help pages still have the SHA-256 "d0af1b843032bddb180d0c56358062c8ec26ebac8b31df9426730426b280c7c5"

  Scenario: The getting-started guide explains how to write a request
    Then help-states-request-shape: this command exits 0:
      """
      grep -q '^### Writing a request$' docs/getting-started.md && grep -q 'kogen intent check-request' docs/getting-started.md
      """
    And help-states-request-shape: the subsection "### Writing a request" of "## 4. Shape" is at most 600 bytes
    And help-states-request-shape: that subsection says:
      | Problem                    |
      | Need                       |
      | unchanged                  |
      | numbered                   |
      | Acceptance                 |
      | fail today                 |
      | one problem per request    |
      | kogen intent check-request |
      | before                     |

  Scenario: The packaging README revises an Intent with intent shape
    Then help-states-request-shape: "packaging/README.md" has this whole line:
      """
      kogen intent shape my-feature ../correction.md --revise <full-sha256-from-review-card>
      """
    And help-states-request-shape: the kogen intent commands in the code blocks of "packaging/README.md" are, in order:
      | kogen intent shape my-feature ../request.md                                            |
      | kogen intent shape my-feature ../correction.md --revise <full-sha256-from-review-card> |
      | kogen intent approve my-feature                                                        |
      | kogen intent build my-feature                                                          |
