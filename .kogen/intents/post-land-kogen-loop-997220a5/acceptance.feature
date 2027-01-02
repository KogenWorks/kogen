Feature: Kogen takes in kogen-loop 997220a5

  Background:
    Given post-land-kogen-loop-997220a5: the Go module in "cli"

  Scenario: The pin and the copy are kogen-loop 997220a5
    Then post-land-kogen-loop-997220a5: go.mod requires kogen-loop at "v0.0.0-20270101222742-997220a51864"
    And post-land-kogen-loop-997220a5: the loop pin names source "997220a518646c3df94a20ba17d7c3f0e7c98d72" in state "clean"
    And post-land-kogen-loop-997220a5: the loop pin has 278 files and digest "f1e73fb2770c04ebe710386956573f8f09bb195a5cd8e42fd994354d56aeff3e"
    And post-land-kogen-loop-997220a5: the named test "TestLoopPin" passes

  Scenario: Kogen builds and vets with kogen-loop 997220a51864
    Then post-land-kogen-loop-997220a5: go.mod requires kogen-loop at "v0.0.0-20270101222742-997220a51864"
    And post-land-kogen-loop-997220a5: "go build ./..." succeeds
    And post-land-kogen-loop-997220a5: "go vet ./..." succeeds

  Scenario: The provider list names no Gemini model
    Then post-land-kogen-loop-997220a5: go.mod requires kogen-loop at "v0.0.0-20270101222742-997220a51864"
    And post-land-kogen-loop-997220a5: "kogen provider list" shows "chatgpt-sol-6-1:" and names no "gemini" model
