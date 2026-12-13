Feature: Filtered usage groups keep their measured phase time
  This feature checks that kogen intent usage keeps the measured phase time of a group when only a phase filter is given, and keeps it null everywhere else.

  Background:
    Given usage-preserve-filtered-phase-durations: the kogen CLI built from the current sources
    And usage-preserve-filtered-phase-durations: these measured phase intervals were recorded
      | run      | slug  | phase  | wall_ms |
      | a1b2c3d4 | alpha | build  | 1200    |
      | a1b2c3d4 | alpha | build  | 800     |
      | a1b2c3d4 | alpha | review | 500     |
      | e5f6a7b8 | beta  | build  | 300     |
      | e5f6a7b8 | beta  | review | 700     |
    And usage-preserve-filtered-phase-durations: these requests were recorded
      | run      | phase  | role     | model   | input | response_wall_ms |
      | a1b2c3d4 | build  | builder  | model-x | 100   | 7                |
      | a1b2c3d4 | build  | builder  | model-x | 200   | 7                |
      | a1b2c3d4 | review | reviewer | model-y | 50    | 9                |
      | e5f6a7b8 | build  | builder  | model-x | 400   | 7                |
      | e5f6a7b8 | review | reviewer | model-y | 60    | 9                |
      | e5f6a7b8 | verify | checker  | model-z | 30    | 5                |

  Scenario: The phase filter keeps each phase's measured time in its group and in the totals
    When usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --phase build"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --phase review"
    Then usage-preserve-filtered-phase-durations: the answer for "--group-by phase" has the group "phase=build" with 3 requests, 700 input tokens and phase_wall_ms "2300"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase build" has exactly the groups "phase=build"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase build" has the group "phase=build" with 3 requests, 700 input tokens and phase_wall_ms "2300"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase build" has totals of 3 requests, 700 input tokens and phase_wall_ms "2300"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase review" has exactly the groups "phase=review"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase review" has the group "phase=review" with 2 requests, 110 input tokens and phase_wall_ms "1200"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase review" has totals of 2 requests, 110 input tokens and phase_wall_ms "1200"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase build" has the same response fields as the answer for "--group-by phase"

  Scenario: A phase filter sums only that phase's intervals for each slug group
    When usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by slug"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by slug --phase build"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase,slug --phase build"
    Then usage-preserve-filtered-phase-durations: the answer for "--group-by slug" has the group "slug=alpha" with 3 requests, 350 input tokens and phase_wall_ms "2500"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by slug" has the group "slug=beta" with 3 requests, 490 input tokens and phase_wall_ms "1000"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by slug --phase build" has the group "slug=alpha" with 2 requests, 300 input tokens and phase_wall_ms "2000"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by slug --phase build" has the group "slug=beta" with 1 requests, 400 input tokens and phase_wall_ms "300"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase,slug --phase build" has the group "phase=build,slug=alpha" with 2 requests, 300 input tokens and phase_wall_ms "2000"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase,slug --phase build" has the group "phase=build,slug=beta" with 1 requests, 400 input tokens and phase_wall_ms "300"

  Scenario: Slices without attributable timing keep phase_wall_ms null
    When usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --role builder"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --phase build --role builder"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --model model-x"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --since 2026-11-20T00:00:00Z"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --until 2026-11-21T00:00:00Z"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --slug alpha"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase,role --phase build"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by model --phase build"
    And usage-preserve-filtered-phase-durations: I run kogen intent usage with the arguments "--group-by phase --phase verify"
    Then usage-preserve-filtered-phase-durations: the answer for "--group-by phase --role builder" has the group "phase=build" with 3 requests, 700 input tokens and phase_wall_ms "null"
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --role builder" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --phase build --role builder" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --model model-x" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --since 2026-11-20T00:00:00Z" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --until 2026-11-21T00:00:00Z" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase --slug alpha" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by phase,role --phase build" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: every group in the answer for "--group-by model --phase build" has phase_wall_ms null
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase verify" has the group "phase=verify" with 1 requests, 30 input tokens and phase_wall_ms "null"
    And usage-preserve-filtered-phase-durations: the answer for "--group-by phase --phase verify" has totals of 1 requests, 30 input tokens and phase_wall_ms "null"
