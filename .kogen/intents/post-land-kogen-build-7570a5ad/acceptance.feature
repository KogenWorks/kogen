Feature: kogen works with the landed kogen-build commit

  Scenario: The build, vet and prose request test pass with kogen-build 7570a5ad02ff
    Given post-land-kogen-build-7570a5ad: a temporary module file that pins kogen-build to "v0.0.0-20261230115951-7570a5ad02ff"
    Then post-land-kogen-build-7570a5ad: go build and go vet pass with that pin
    And post-land-kogen-build-7570a5ad: the Go test "TestKnowledgeStudioRules/prose_request_as_intent" passes with that pin
