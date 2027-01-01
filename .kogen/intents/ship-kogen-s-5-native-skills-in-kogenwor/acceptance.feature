# model: none — static skill files and a documentation link; no state, order or concurrency
Feature: Kogen ships its native skills

  Scenario: 1. The repository ships the five native skills
    When ship-kogen-skills: every skill folder of the repository is installed into a fresh agent home
    Then ship-kogen-skills: the installed skills are:
      | shape-intent          |
      | build-intent          |
      | verify-intent         |
      | review-candidate      |
      | qualify-build-project |

  Scenario Outline: 2. <skill> is a valid, portable skill
    When ship-kogen-skills: every skill folder of the repository is installed into a fresh agent home
    Then ship-kogen-skills: the installed "<skill>" skill declares its name and when to use it
    And ship-kogen-skills: the installed "<skill>" skill has numbered workflow steps
    And ship-kogen-skills: the installed "<skill>" skill holds no personal or machine-specific path
    And ship-kogen-skills: every kogen command in the installed "<skill>" skill is known to the kogen program

    Examples:
      | skill                 |
      | shape-intent          |
      | build-intent          |
      | verify-intent         |
      | review-candidate      |
      | qualify-build-project |

  Scenario: 3. The README leads to every shipped skill
    Then ship-kogen-skills: README.md links to the SKILL.md of:
      | shape-intent          |
      | build-intent          |
      | verify-intent         |
      | review-candidate      |
      | qualify-build-project |
