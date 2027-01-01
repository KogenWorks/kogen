# model: none — static guidance text in two skills; no state, order or concurrency
Feature: New commands are checked against the existing user entry points

  Scenario: 1. Shaping guidance requires inspecting the entry points of a new command
    When check-entry-points: the skills are installed into a fresh agent home
    Then check-entry-points: a workflow step of the installed "shape-intent" skill requires to "inspect" for a new user-facing command:
      | --help   |
      | sibling  |
      | error    |
      | default  |

  Scenario: 2. Review guidance requires verifying the entry points of a new command
    When check-entry-points: the skills are installed into a fresh agent home
    Then check-entry-points: a workflow step of the installed "review-candidate" skill requires to "verify" for a new user-facing command:
      | --help   |
      | sibling  |
      | error    |
      | default  |

  Scenario Outline: 3. The check is an item of the standard <skill> checklist
    When check-entry-points: the skills are installed into a fresh agent home
    Then check-entry-points: the installed "<skill>" workflow is numbered without gaps and one item covers a new user-facing command

    Examples:
      | skill            |
      | shape-intent     |
      | review-candidate |
