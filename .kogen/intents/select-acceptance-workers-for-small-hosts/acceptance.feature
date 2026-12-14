Feature: Select acceptance workers for small hosts

  This feature runs the real npm test script of test/acceptance in tiny local fixtures. Node's os.availableParallelism() is replaced by a fixed CPU count for each run.

  Scenario: One available CPU runs one worker
    Given select-acceptance-workers-for-small-hosts: CPU availability of 1
    When select-acceptance-workers-for-small-hosts: npm test runs the "count" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 0
    And select-acceptance-workers-for-small-hosts: the fixture recorded 1 Cucumber workers

  Scenario: Two available CPUs run one worker
    Given select-acceptance-workers-for-small-hosts: CPU availability of 2
    When select-acceptance-workers-for-small-hosts: npm test runs the "count" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 0
    And select-acceptance-workers-for-small-hosts: the fixture recorded 1 Cucumber workers

  Scenario: Four available CPUs run eight workers
    Given select-acceptance-workers-for-small-hosts: CPU availability of 4
    When select-acceptance-workers-for-small-hosts: npm test runs the "count" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 0
    And select-acceptance-workers-for-small-hosts: the fixture recorded 8 Cucumber workers

  Scenario: The live scenarios are excluded
    Given select-acceptance-workers-for-small-hosts: CPU availability of 4
    When select-acceptance-workers-for-small-hosts: npm test runs the "selection" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 0
    And select-acceptance-workers-for-small-hosts: the fixture ran the normal scenario but not the live scenario

  Scenario: A pending step fails the run under strict selection
    Given select-acceptance-workers-for-small-hosts: CPU availability of 1
    When select-acceptance-workers-for-small-hosts: npm test runs the "strict" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 1

  Scenario: The JSON formatter argument reaches Cucumber
    Given select-acceptance-workers-for-small-hosts: CPU availability of 1
    When select-acceptance-workers-for-small-hosts: npm test runs the "count" fixture forwarding the JSON formatter
    Then select-acceptance-workers-for-small-hosts: the command exits with status 0
    And select-acceptance-workers-for-small-hosts: the JSON report lists the scenario "records the worker total" as passed

  Scenario: A failing step reaches the caller with status 1
    Given select-acceptance-workers-for-small-hosts: CPU availability of 4
    When select-acceptance-workers-for-small-hosts: npm test runs the "failing" fixture
    Then select-acceptance-workers-for-small-hosts: the command exits with status 1
    And select-acceptance-workers-for-small-hosts: the output names the deliberate failure

  Scenario: Only the worker selection of the test script changes
    Then select-acceptance-workers-for-small-hosts: the test script keeps its other options and reads no environment variable

  Scenario: The README describes the worker selection
    Then select-acceptance-workers-for-small-hosts: the README describes the worker selection and keeps its other statements

  Scenario: Acceptance steps and hooks set no positive deadline
    Then select-acceptance-workers-for-small-hosts: no acceptance step or hook sets a positive deadline
