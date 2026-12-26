Feature: Request Intent opt-in in the kogen command
  This feature covers the variable KOGEN_SHAPE_REQUEST_INTENT and the documents that describe it.

  Scenario: Only intent shape keeps the opt-in in its session
    Given accept-request-as-intent-components: a project whose setup and acceptance commands record KOGEN_SHAPE_REQUEST_INTENT
    When accept-request-as-intent-components: kogen intent approve runs with KOGEN_SHAPE_REQUEST_INTENT set to "1"
    And accept-request-as-intent-components: kogen intent shape runs with KOGEN_SHAPE_REQUEST_INTENT set to "1"
    Then accept-request-as-intent-components: the setup and acceptance commands of approve saw ""
    And accept-request-as-intent-components: the setup command of shape saw "1"

  Scenario: Help for intent shape documents the opt-in
    When accept-request-as-intent-components: the built kogen prints the help of intent shape
    Then accept-request-as-intent-components: the help states "KOGEN_SHAPE_REQUEST_INTENT=1"
    And accept-request-as-intent-components: the help states "scripts/screen"
    And accept-request-as-intent-components: the help states "protected or earlier-Intent path"

  Scenario: The shaping chapter has the request Intent section
    Then accept-request-as-intent-components: the command "grep -q '^## The request as the Intent$' spec/prose/02-shaping.md" exits 0

  Scenario Outline: Request file check of the <file>
    Then accept-request-as-intent-components: the command "<command>" exits 0

    Examples:
      | file                  | command |
      | README                | grep -q 'KOGEN_SHAPE_REQUEST_INTENT=1' README.md |
      | help source           | grep -q 'KOGEN_SHAPE_REQUEST_INTENT=1' cli/help.go |
      | engine                | grep -q 'KOGEN_SHAPE_REQUEST_INTENT' cli/engine.go |
      | run record helper     | grep -q 'KOGEN_SHAPE_REQUEST_INTENT=' cli/run_record_test.go |
      | three other chapters  | grep -q 'request Intent (chapter 02)' spec/prose/01-project-setup.md && grep -q 'request Intent (chapter 02)' spec/prose/04-building.md && grep -q 'request Intent (chapter 02)' spec/prose/06-reviewing.md |
      | specification index   | grep -q 'builder and reviewer of an Intent a model wrote' spec/README.md |
