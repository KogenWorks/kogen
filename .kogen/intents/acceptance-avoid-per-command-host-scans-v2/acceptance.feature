Feature: Acceptance commands are not polled by recurring host process scans

  This feature runs a fake Kogen command that leaves a supervised descendant process group, through the real acceptance world, with every ps invocation counted.

  Scenario: A command with argument observation off causes no recurring host scans and its supervised group is stopped on teardown
    When acceptance-avoid-per-command-host-scans-v2: a Kogen command with a supervised descendant group runs for 1500 milliseconds with process argument observation off and is then torn down
    Then acceptance-avoid-per-command-host-scans-v2: at most 1 host process listing by ps ran while the command was active
    And acceptance-avoid-per-command-host-scans-v2: the supervised descendant group was running before teardown
    And acceptance-avoid-per-command-host-scans-v2: no process of the supervised descendant group is running after teardown

  Scenario: A command with argument observation on still has its descendant process arguments observed and its group stopped
    When acceptance-avoid-per-command-host-scans-v2: a Kogen command with a supervised descendant group runs for 1500 milliseconds with process argument observation on and is then torn down
    Then acceptance-avoid-per-command-host-scans-v2: the observed process arguments include "__kogen_supervise"
    And acceptance-avoid-per-command-host-scans-v2: no process of the supervised descendant group is running after teardown
