Feature: Sign-in listener scenarios never overlap
  This feature verifies that acceptance scenarios starting kogen provider login chatgpt
  so that it listens are serialized by a host-wide exclusive lock, that redirect connection
  failures include the login command stderr, and that a regression script beside
  test/acceptance/fixed-wait-regression.cjs passes.

  Scenario: Two concurrent processes running the wrong-state login scenario never overlap and both pass
    When sign-in-listener-scenarios-never-overlap: two processes start "A redirect with the wrong state is ignored and the right one succeeds" in "spec/features/08-chatgpt.feature" at the same time
    Then sign-in-listener-scenarios-never-overlap: both concurrent runs pass with zero scenario overlap
    And sign-in-listener-scenarios-never-overlap: "spec/features/08-chatgpt.feature" is unchanged

  Scenario: A background login scenario and a stdin-redirect login scenario never overlap
    When sign-in-listener-scenarios-never-overlap: one process starts "A redirect with the wrong state is ignored and the right one succeeds" and another starts "Login by pasting the redirect URL on a machine whose browser is elsewhere" in "spec/features/08-chatgpt.feature" at the same time
    Then sign-in-listener-scenarios-never-overlap: both concurrent runs pass with zero scenario overlap

  Scenario: A held 127.0.0.1:1455 listener surfaces the login command stderr on redirect failure
    When sign-in-listener-scenarios-never-overlap: "A redirect with the wrong state is ignored and the right one succeeds" in "spec/features/08-chatgpt.feature" runs while an unrelated listener holds 127.0.0.1:1455
    Then sign-in-listener-scenarios-never-overlap: the run fails at "the browser sends a redirect with the wrong state" with output containing "cannot listen on 127.0.0.1:1455"

  Scenario: A regression script beside test/acceptance/fixed-wait-regression.cjs passes
    When sign-in-listener-scenarios-never-overlap: the new regression script beside "test/acceptance/fixed-wait-regression.cjs" runs
    Then sign-in-listener-scenarios-never-overlap: the regression script exits 0
