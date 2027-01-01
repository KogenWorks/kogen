Feature: kogen builds against kogen-build cc7cc8ae

  This feature covers the three acceptance items. Item 3, `cd cli && go test ./...` passes,
  is checked here for the consuming packages and test compilation; the configured suite check
  runs every test in cli/.

  Scenario: The kogen module uses the new kogen-build
    Given bump-kogen-build-cc7cc8ae-cli-go-mod: the Go module in "cli"
    Then bump-kogen-build-cc7cc8ae-cli-go-mod: its go.mod requires "github.com/KogenAI/kogen-build" at "v0.0.0-20270101150840-cc7cc8aeb8c6"
    And bump-kogen-build-cc7cc8ae-cli-go-mod: its go.sum records "github.com/KogenAI/kogen-build" at "v0.0.0-20270101150840-cc7cc8aeb8c6" and go mod tidy leaves no diff
    And bump-kogen-build-cc7cc8ae-cli-go-mod: go test passes for "./consumes/..."
    And bump-kogen-build-cc7cc8ae-cli-go-mod: every test package matched by "./..." compiles
