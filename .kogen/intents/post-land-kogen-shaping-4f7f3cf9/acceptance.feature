Feature: kogen works with the landed kogen-shaping commit

  This feature keeps the kogen command and its tests working with kogen-shaping 4f7f3cf9575b, through the later pinned commit that contains it.

  Scenario: The command module builds and vets
    Given post-land-kogen-shaping-4f7f3cf9: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-4f7f3cf9: the selected version of "github.com/KogenAI/kogen-shaping" is "v0.0.0-20261231013649-a3286dc2d4a5"
    And post-land-kogen-shaping-4f7f3cf9: "go build ./..." succeeds in the command module
    And post-land-kogen-shaping-4f7f3cf9: "go vet ./..." succeeds in the command module

  Scenario: The reported command tests pass
    Given post-land-kogen-shaping-4f7f3cf9: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-4f7f3cf9: these command tests run and pass:
      | TestKnowledgeStudioRules                                            |
      | TestKnowledgeStudioRules/model_shape_six_boundaries_and_fail_closed |
      | TestKnowledgeStudioRules/fresh_attempt_fetches_r2                   |

  Scenario: The reported installed-command scenarios pass
    Given post-land-kogen-shaping-4f7f3cf9: the release archive is packaged
    Then post-land-kogen-shaping-4f7f3cf9: these installed-command scenarios run and pass:
      | A complete request from stdin becomes a ready Intent and nothing is approved |
      | Intent rules                                                                 |
