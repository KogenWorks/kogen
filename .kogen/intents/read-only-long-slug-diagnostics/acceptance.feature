@read-only-long-slug-diagnostics
Feature: Read-only diagnostics resolve a long original name

  Scenario Outline: Either spelling reaches the same package and retained diagnostic
    Given read-only-long-slug-diagnostics: a disposable project whose <kind> record maps "kogen-coordinator-reject-dangling-local-configuration-links" to "<settled>" with a retained diagnostic
    When read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "<settled>"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug> contract_review" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug> contract_review" with the name "<settled>"
    Then read-only-long-slug-diagnostics: runs 1 and 2 are equivalent and exit with 1
    And read-only-long-slug-diagnostics: run 1 is a blocked preflight result for the slug "<settled>"
    And read-only-long-slug-diagnostics: runs 3 and 4 are equivalent and exit with 3
    And read-only-long-slug-diagnostics: run 3 reports the retained finding
    And read-only-long-slug-diagnostics: the project files, Git state and local records are unchanged and no provider was asked

    Examples:
      | kind      | settled                                          |
      | local     | kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265 |
      | published | kogen-coordinat-cccccccccccccccccccccccccccccccc |
      | local     | kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa |

  Scenario: Distinct owners never read one another's records
    Given read-only-long-slug-diagnostics: a disposable project whose local record maps "kogen-coordinator-reject-dangling-local-configuration-links" to "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" with a retained diagnostic
    And read-only-long-slug-diagnostics: the local record also maps "kogen-coordinator-reject-dangling-local-configuration-links-again" to "kogen-coordinat-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
    When read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "kogen-coordinator-reject-dangling-local-configuration-links-again"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug> contract_review" with the name "kogen-coordinator-reject-dangling-local-configuration-links-again"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug> contract_review" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    Then read-only-long-slug-diagnostics: run 1 is a blocked preflight result for the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265"
    And read-only-long-slug-diagnostics: run 2 is a blocked preflight result for the slug "kogen-coordinat-bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
    And read-only-long-slug-diagnostics: run 3 reports no retained finding because no diagnostic is retained for that name
    And read-only-long-slug-diagnostics: run 4 reports the retained finding
    And read-only-long-slug-diagnostics: the project files, Git state and local records are unchanged and no provider was asked

  Scenario: A valid long name without a record reaches the ordinary results and writes nothing
    Given read-only-long-slug-diagnostics: a disposable project with no slug records and no draft
    When read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug>" with the name "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent preflight <slug> --json" with the name "Kogen_coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: I run "intent recheck <slug>" with the name "Kogen_coordinator-reject-dangling-local-configuration-links"
    Then read-only-long-slug-diagnostics: run 1 is a blocked preflight result for a valid slug other than "kogen-coordinator-reject-dangling-local-configuration-links"
    And read-only-long-slug-diagnostics: run 2 reports no retained finding because no diagnostic is retained for that name
    And read-only-long-slug-diagnostics: run 3 is refused as a malformed preflight name with exit 2
    And read-only-long-slug-diagnostics: run 4 is refused as an invalid slug with exit 2
    And read-only-long-slug-diagnostics: the project files, Git state and local records are unchanged and no provider was asked
