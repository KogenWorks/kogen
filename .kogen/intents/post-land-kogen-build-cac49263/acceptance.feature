Feature: The prose request test fits the landed kogen-build commit

  Scenario: The prose request test passes with either kogen-build commit
    Given post-land-kogen-build-cac49263: a temporary module file that pins kogen-build to "v0.0.0-20261230090712-cac49263a8ef"
    Then post-land-kogen-build-cac49263: the Go test "TestKnowledgeStudioRules/prose_request_as_intent" passes with that pin
    And post-land-kogen-build-cac49263: the Go test "TestKnowledgeStudioRules/prose_request_as_intent" passes with the repository pin
