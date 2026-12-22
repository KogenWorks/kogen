Feature: The specification states the acceptance time limit
  This feature checks that the specification describes the limit of the acceptance command in Build verification and the setting that changes it.

  Scenario: LOOP-11 states the time limit of the acceptance command
    Then spec-states-acceptance-time-limit: file "spec/prose/04-building.md" does not contain "the acceptance command and Quint run with stdin closed; these commands have no time limit"
    And spec-states-acceptance-time-limit: the "LOOP-11" paragraph of "spec/prose/04-building.md" contains each of:
      | `commands.acceptance.timeout`     |
      | 30 minutes                        |
      | `none`                            |
      | the pass is red                   |
      | no time limit                     |
      | `environment/command_no_progress` |

  Scenario: SET-8 names the acceptance time limit setting
    Then spec-states-acceptance-time-limit: the "SET-8" paragraph of "spec/prose/01-project-setup.md" contains each of:
      | `commands.acceptance.timeout` |
      | `none`                        |
      | `s`                           |
      | `m`                           |
      | `h`                           |
      | 30 minutes                    |

  Scenario: The configuration reference agrees with LOOP-11
    Then spec-states-acceptance-time-limit: file "spec/reference/configuration-details.md" does not contain "stdin closed and no time limit"
    And spec-states-acceptance-time-limit: the "Commands" bullet of "spec/reference/configuration-details.md" contains each of:
      | `commands.acceptance.timeout` |
      | 30 minutes                    |
      | `none`                        |
