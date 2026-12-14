@usage-match-recorded-long-name-owner
Feature: Usage selects records by the original spelling of a recorded long name

  This feature covers the usage slug filter for a valid original name longer than 48 characters whose settled name is recorded in a published or local identity file.

  Scenario Outline: The original and the settled spelling select identical records
    Given usage-match-recorded-long-name-owner: a disposable Kogen project
    And usage-match-recorded-long-name-owner: run "123abcde" recorded under the slug "<settled>" has a completed Build provider_call with 19 input tokens
    And usage-match-recorded-long-name-owner: a <kind> identity file named "<settled>" contains the original spelling "kogen-coordinator-reject-dangling-local-configuration-links"
    When usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "<settled>" with --project from an unrelated directory
    Then usage-match-recorded-long-name-owner: query 1 selected 1 request with 19 input tokens
    And usage-match-recorded-long-name-owner: query 2 selected 1 request with 19 input tokens
    And usage-match-recorded-long-name-owner: queries 1 and 2 selected identical records, totals and groups
    And usage-match-recorded-long-name-owner: the scope of query 1 filters on the slug "<settled>"

    Examples:
      | kind      | settled                                          |
      | local     | kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265 |
      | published | kogen-coordinat-cccccccccccccccccccccccccccccccc |
      | local     | kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa |

  Scenario: Owners of names with the same prefix and a later collision select only their own records
    Given usage-match-recorded-long-name-owner: a disposable Kogen project
    And usage-match-recorded-long-name-owner: run "123abcde" recorded under the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" has a completed Build provider_call with 19 input tokens
    And usage-match-recorded-long-name-owner: run "456abcde" recorded under the slug "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" has a completed Build provider_call with 7 input tokens
    And usage-match-recorded-long-name-owner: a local identity file named "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" contains the original spelling "kogen-coordinator-reject-dangling-local-configuration-links-again"
    And usage-match-recorded-long-name-owner: a local identity file named "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" contains the original spelling "kogen-coordinator-reject-dangling-local-configuration-links"
    When usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links-again" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" with --project from an unrelated directory
    Then usage-match-recorded-long-name-owner: query 1 selected 1 request with 7 input tokens
    And usage-match-recorded-long-name-owner: queries 1 and 2 selected identical records, totals and groups
    And usage-match-recorded-long-name-owner: query 3 selected 1 request with 19 input tokens
    And usage-match-recorded-long-name-owner: queries 3 and 4 selected identical records, totals and groups

  Scenario: A name is selected by its original spelling only once its identity exists and usage changes no file
    Given usage-match-recorded-long-name-owner: a disposable Kogen project
    And usage-match-recorded-long-name-owner: run "123abcde" recorded under the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" has a completed Build provider_call with 19 input tokens
    And usage-match-recorded-long-name-owner: the project files are recorded
    When usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    Then usage-match-recorded-long-name-owner: query 1 selected 1 request with 19 input tokens
    And usage-match-recorded-long-name-owner: query 2 selected no requests
    And usage-match-recorded-long-name-owner: the scope of query 2 filters on the slug "kogen-coordinator-reject-dangling-local-configuration-links"
    And usage-match-recorded-long-name-owner: the project files are unchanged since they were recorded
    When usage-match-recorded-long-name-owner: I add a local identity file named "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" containing the original spelling "kogen-coordinator-reject-dangling-local-configuration-links"
    And usage-match-recorded-long-name-owner: the project files are recorded
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    Then usage-match-recorded-long-name-owner: query 3 selected 1 request with 19 input tokens
    And usage-match-recorded-long-name-owner: queries 1 and 3 selected identical records, totals and groups
    And usage-match-recorded-long-name-owner: the project files are unchanged since they were recorded

  Scenario: Short, invalid and unowned filters keep their meaning
    Given usage-match-recorded-long-name-owner: a disposable Kogen project
    And usage-match-recorded-long-name-owner: run "123abcde" recorded under the slug "fixture" has a completed Build provider_call with 5 input tokens
    And usage-match-recorded-long-name-owner: run "456abcde" recorded under the slug "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265" has a completed Build provider_call with 19 input tokens
    And usage-match-recorded-long-name-owner: the project files are recorded
    When usage-match-recorded-long-name-owner: I query usage for the slug "fixture" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "kogen-coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    And usage-match-recorded-long-name-owner: I query usage for the slug "Kogen_coordinator-reject-dangling-local-configuration-links" with --project from an unrelated directory
    Then usage-match-recorded-long-name-owner: query 1 selected 1 request with 5 input tokens
    And usage-match-recorded-long-name-owner: query 2 selected no requests
    And usage-match-recorded-long-name-owner: the scope of query 2 filters on the slug "kogen-coordinator-reject-dangling-local-configuration-links"
    And usage-match-recorded-long-name-owner: query 3 selected no requests
    And usage-match-recorded-long-name-owner: the scope of query 3 filters on the slug "Kogen_coordinator-reject-dangling-local-configuration-links"
    And usage-match-recorded-long-name-owner: the project files are unchanged since they were recorded
