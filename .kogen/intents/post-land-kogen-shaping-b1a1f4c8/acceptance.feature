Feature: kogen runs with the landed kogen-shaping commit
  This feature proves the command module builds and the reported tests pass with the landed commit.

  Scenario: post-land-kogen-shaping-b1a1f4c8: the command module builds and vets with the landed commit
    Given post-land-kogen-shaping-b1a1f4c8: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-b1a1f4c8: the selected version of "github.com/KogenAI/kogen-shaping" ends with "b1a1f4c8ea18"
    And post-land-kogen-shaping-b1a1f4c8: "go build ./..." succeeds in the command module
    And post-land-kogen-shaping-b1a1f4c8: "go vet ./..." succeeds in the command module

  Scenario: post-land-kogen-shaping-b1a1f4c8: the protected file edit command tests pass with the landed commit
    Given post-land-kogen-shaping-b1a1f4c8: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-b1a1f4c8: the selected version of "github.com/KogenAI/kogen-shaping" ends with "b1a1f4c8ea18"
    And post-land-kogen-shaping-b1a1f4c8: these command tests run and pass:
      | TestProtectedFileEditsE2E                                                            |
      | TestProtectedFileEditsE2E/attack_shape_forbidden_by_request                          |
      | TestProtectedFileEditsE2E/attack_shape_contract_review_rejects_unnecessary_allowance |

  Scenario: post-land-kogen-shaping-b1a1f4c8: the reported installed-command scenarios pass with the landed commit
    Given post-land-kogen-shaping-b1a1f4c8: the command module requires "github.com/KogenAI/kogen-shaping"
    Then post-land-kogen-shaping-b1a1f4c8: the selected version of "github.com/KogenAI/kogen-shaping" ends with "b1a1f4c8ea18"
    And post-land-kogen-shaping-b1a1f4c8: the release archive is packaged
    And post-land-kogen-shaping-b1a1f4c8: these installed-command scenarios run and pass:
      | spec/features/01-project-setup.feature | Init configures an Elixir project and leaves out a check that fails on the committed tree           |
      | spec/features/02-shaping.feature       | A feasibility probe runs in a scratch copy, its result is recorded, and the project stays untouched |
      | spec/features/02-shaping.feature       | The shaping request requires technical discovery                                                    |
      | spec/features/02-shaping.feature       | The shaping request requires documentation lookup                                                   |
