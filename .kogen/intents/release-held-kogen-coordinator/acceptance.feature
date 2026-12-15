Feature: CLI models readiness across Coordinator versions
  EU2 20261215T193319Z all.checks.log: cli/readiness/readiness_test.go:297
  reported models.build.provider opencode-go is no longer supported on d18346287944.
  Replace only local Build opencode-go/kimi-k3 and its login text. For example,
  chatgpt/gpt-6.1-terra gives build: chatgpt has no stored login and
  kogen provider login supergrok; kogen provider login chatgpt.
  Team shape, build and review use supergrok/grok-4.7; all efforts are high.

  Scenario: Offline role precedence
    Then release-held-kogen-coordinator: the focused regression passes with the approved fixture
      | main | v0.0.0-20261214163701-58c78d64fa5a |
      | candidate | v0.0.0-20261215171040-d18346287944 |
      | team | supergrok |
      | detail | shape: supergrok has no stored login; build: @local has no stored login; review: supergrok has no stored login |
      | fixes | kogen provider login supergrok; kogen provider login @local |
      | invalid | provider: nowhere |
      | precedence | TestModelsChecks/the_host-local_models_file_wins_per_role |
      | refused | TestModelsChecks/a_refused_models_file_is_a_fail_line_naming_the_file |
