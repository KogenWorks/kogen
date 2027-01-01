Feature: Spec check interrupt test tolerates a loaded host and still catches hangs

  # "Keep every behaviour check (parallel launch, non-zero exit on SIGTERM, no surviving child pids)."
  # model: none — the change only widens test waits; no product state or ordering changes
  # The spec check tests are the product here: each scenario runs them with go test in a private
  # copy of the repository, after changing that copy's spec/check.sh to be slow, hung or wrong.
  # The full "go test ./..." of Acceptance 3 is run by the configured suite check, not repeated here.

  Scenario: Delayed start or exit under load does not fail the tests
    When the interrupt test runs against these delayed versions of check.sh
      | delay                                |
      | starts its lanes 25 seconds late     |
      | exits 25 seconds after SIGTERM       |
      | leaves children alive for 3 seconds  |
    Then every run passes

  Scenario: A genuine hang fails after a bounded wait and names what it waited for
    When the interrupt test runs against these hung versions of check.sh
      | hang                       |
      | never starts its lanes     |
      | never exits after SIGTERM  |
      | leaves children running    |
    Then each run fails within 5 minutes naming its wait
      | hang                       | message                                          |
      | never starts its lanes     | waiting for the Quint runs to start              |
      | never exits after SIGTERM  | waiting for check.sh to exit after SIGTERM       |
      | leaves children running    | is still running .*waited .* for it to exit      |

  Scenario: The behaviour checks still hold
    When the spec check tests run against the unchanged check.sh
    Then every run passes
    When check.sh exits 0 after SIGTERM
    Then the run fails printing "check.sh exited 0 after SIGTERM"
    When check.sh runs its Quint invocations one by one
    Then the run fails printing "Quint invocations never overlapped"
