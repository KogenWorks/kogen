Feature: Adopt kogen-build without compatible endpoints
  This feature checks that Kogen adopts a newer kogen-build main without
  forwarding base_url, builds and vets cleanly with the affected tests passing,
  and configures no removed provider in Build tests.

  Scenario: kogen-build dependency is updated past the previous pin
    Then release-held-kogen-build-5341c440: cli/go.mod pins a kogen-build version newer than v0.0.0-20261229173556-0e858a03589d without BaseURL forwarding

  Scenario: Kogen builds, vets, and passes the affected end-to-end tests
    Then release-held-kogen-build-5341c440: go build, go vet, TestProtectedFileEditsE2E, and TestKnowledgeStudioRules pass in cli

  Scenario: No Kogen test configures a removed provider for a Build
    Then release-held-kogen-build-5341c440: no cli test file configures a removed provider in models YAML
