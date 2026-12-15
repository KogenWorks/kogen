@kogen-recheck-reject-null-custody-line
Feature: Recheck requires object lines in retained custody

  Background:
    Given kogen-recheck-reject-null-custody-line: a current retained session with static_checks and session_end object lines

  Scenario: Reject null before the retained session events
    Given kogen-recheck-reject-null-custody-line: the line "null" is inserted at position 0
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "unreadable retained custody"

  Scenario: Reject null between the retained session events
    Given kogen-recheck-reject-null-custody-line: the line "  null  " is inserted at position 1
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "unreadable retained custody"

  Scenario: Reject a blank line between the retained session events
    Given kogen-recheck-reject-null-custody-line: the line "" is inserted at position 1
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "unreadable retained custody"

  Scenario Outline: Reject <kind> between the retained session events
    Given kogen-recheck-reject-null-custody-line: the line <raw> is inserted at position 1
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "unreadable retained custody"

    Examples:
      | kind                   | raw      |
      | a whitespace-only line | "  "     |
      | an array               | "[]"     |
      | a string               | '"text"' |
      | a number               | "42"     |
      | a boolean              | "true"   |
      | two JSON values        | "{} {}"  |

  Scenario: Retain the diagnostic for object-only custody
    Given kogen-recheck-reject-null-custody-line: the object lines have surrounding whitespace and include an empty object
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "contract_review is unavailable for model-free recheck; retained findings are not a new verdict"

  Scenario: Reject a null line larger than the former scanner capacity
    Given kogen-recheck-reject-null-custody-line: the line "null" is inserted at position 1
    And kogen-recheck-reject-null-custody-line: the line at position 1 has 16 MiB of leading JSON whitespace
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "unreadable retained custody"

  Scenario: Retain the diagnostic for an object line larger than the former scanner capacity
    Given kogen-recheck-reject-null-custody-line: the line at position 1 has 16 MiB of leading JSON whitespace
    When kogen-recheck-reject-null-custody-line: I run intent recheck fixture contract_review for that checkout
    Then kogen-recheck-reject-null-custody-line: recheck exits 3 with intent/recheck_unavailable and detail "contract_review is unavailable for model-free recheck; retained findings are not a new verdict"
