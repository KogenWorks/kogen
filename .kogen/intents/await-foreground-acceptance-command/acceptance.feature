Feature: A foreground acceptance command is awaited past the inherited deadline

  This feature loads the real step registration of the acceptance harness with its command dispatch held pending and drives Cucumber's own step runner under a controlled clock.

  Scenario: A pending foreground command outlasts the inherited deadline and its late success passes
    When await-foreground-acceptance-command: the foreground step for command "kogen intent build is-even" runs with its command pending while the clock advances 900000 then 2147483647 milliseconds and the command then succeeds
    And await-foreground-acceptance-command: the control step for command "kogen intent build is-even" runs with its command pending while the clock advances 900000 then 2147483647 milliseconds and the command then succeeds
    And await-foreground-acceptance-command: the background step for command "kogen intent build is-even" runs with its command pending while the clock advances 900000 then 2147483647 milliseconds and the command then succeeds
    Then await-foreground-acceptance-command: the foreground step was pending after every clock advance
    And await-foreground-acceptance-command: the foreground step passed
    And await-foreground-acceptance-command: the foreground step dispatched once with the argument "kogen intent build is-even" and no attachment
    And await-foreground-acceptance-command: the control step failed when the clock reached 900000 milliseconds with "function timed out, ensure the callback is executed within 900000 milliseconds"
    And await-foreground-acceptance-command: the background step failed when the clock reached 900000 milliseconds with "function timed out, ensure the callback is executed within 900000 milliseconds"

  Scenario: A real command rejection after the inherited deadline reaches the caller
    When await-foreground-acceptance-command: the foreground step for command "kogen intent build is-even" runs with its command pending while the clock advances 900000 then 2147483647 milliseconds and the command then fails with "dispatch exploded"
    Then await-foreground-acceptance-command: the foreground step was pending after every clock advance
    And await-foreground-acceptance-command: the foreground step failed with "dispatch exploded"
