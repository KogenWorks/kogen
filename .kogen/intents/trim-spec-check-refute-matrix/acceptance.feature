# model: none — this change optimizes Quint invocation count in spec/check.sh without adding state, order, or concurrency behavior
# Acceptance 3 note: host-independent before/after wall-clock comparison cannot be asserted deterministically against a tight deadline on shared runners; the scenario verifies spec/check.sh completes cleanly with a recorded elapsed duration and the measured before/after times are reported in the build summary.
Feature: Reduce spec/check.sh Quint refute overhead

  Scenario: Compatible non-vacuity checks share each model's Safety simulation run
    When trim-spec-check-refute-matrix runs spec/check.sh with Quint invocation logging
    Then trim-spec-check-refute-matrix exits with status 0
    And trim-spec-check-refute-matrix invoked quint run once per model (5 total)

  Scenario: Safety and non-vacuity remain verified for all covered states
    When trim-spec-check-refute-matrix runs spec/check.sh with Quint invocation logging
    Then trim-spec-check-refute-matrix exits with status 0
    And trim-spec-check-refute-matrix output confirms Safety and non-vacuity for:
      | shaping.qnt     | st == Building                                          |
      | shaping.qnt     | st == Built                                             |
      | build.qnt       | phase == Done                                           |
      | build.qnt       | reason == "baseline_changed"                            |
      | build.qnt       | reason == "review_invalid"                              |
      | build.qnt       | reason == "review_blocked"                              |
      | build.qnt       | reason == "build_blocked"                               |
      | build.qnt       | reason == "head_moved"                                  |
      | build.qnt       | reason == "context_exhausted"                           |
      | build.qnt       | reason == "provider"                                    |
      | build.qnt       | reason == "commit_failed"                               |
      | build.qnt       | reason == "hook_changed_commit"                         |
      | build.qnt       | phase == Interrupted                                    |
      | run_control.qnt | status == Ended and signal == SigInt                    |
      | run_control.qnt | status == Ended and signal == SigTerm                   |
      | run_control.qnt | status == Ended and signal == SigHup                    |
      | run_control.qnt | status == Ended and signal == InternalError             |
      | run_control.qnt | status == Ended and signal == InternalError and committed |
      | run_control.qnt | refusal == "build_running"                              |
      | recovery.qnt    | s.phase == "landed"                                     |
      | stages.qnt      | s.phase == "landed"                                     |

  Scenario: spec/check.sh completes cleanly with recorded elapsed time
    When trim-spec-check-refute-matrix runs spec/check.sh with Quint invocation logging
    Then trim-spec-check-refute-matrix exits with status 0
    And trim-spec-check-refute-matrix recorded a positive elapsed duration and printed "spec checks: all ok"
