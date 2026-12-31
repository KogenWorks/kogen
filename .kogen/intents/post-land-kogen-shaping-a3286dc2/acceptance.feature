Feature: kogen works with the landed kogen-shaping commit

  This feature keeps the kogen command and its tests working on kogen-shaping a3286dc2d4a5.

  Scenario: The command module builds and vets with the landed commit
    Given post-land-kogen-shaping-a3286dc2: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-a3286dc2: the selected version of "github.com/KogenAI/kogen-shaping" is "v0.0.0-20261231013649-a3286dc2d4a5"
    And post-land-kogen-shaping-a3286dc2: "go build ./..." succeeds in the command module
    And post-land-kogen-shaping-a3286dc2: "go vet ./..." succeeds in the command module

  Scenario: The failing command tests pass with the landed commit
    Given post-land-kogen-shaping-a3286dc2: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-a3286dc2: the selected version of "github.com/KogenAI/kogen-shaping" is "v0.0.0-20261231013649-a3286dc2d4a5"
    And post-land-kogen-shaping-a3286dc2: these command tests run and pass:
      | TestProtectedFileEditsE2E                                                            |
      | TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle                            |
      | TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance |
      | TestProtectedFileEditsE2E/go_module_pin_move                                         |
      | TestProtectedFileEditsE2E/go_module_breaking_pin_move                                |
      | TestKnowledgeStudioRules                                                             |
      | TestKnowledgeStudioRules/fresh_attempt_fetches_r2                                    |
      | TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed                  |

  Scenario: Installed shaping scenarios pass with the landed commit
    Given post-land-kogen-shaping-a3286dc2: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-a3286dc2: the selected version of "github.com/KogenAI/kogen-shaping" is "v0.0.0-20261231013649-a3286dc2d4a5"
    And post-land-kogen-shaping-a3286dc2: 7 installed-command scenarios pass for:
      | A complete request from stdin becomes a ready Intent and nothing is approved |
      | Intent rules                                                                 |
      | Claude lineup shapes builds reviews and signs one exact-tree commit          |
