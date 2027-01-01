Feature: kogen pins kogen-build 628057965997

  Scenario: The kogen module builds and vets with the new kogen-build pin
    Given pin-kogen-build-62805796: the Go module in "cli"
    Then pin-kogen-build-62805796: its go.mod requires "github.com/KogenAI/kogen-build" at "v0.0.0-20270101183117-628057965997"
    And pin-kogen-build-62805796: its go.sum records "github.com/KogenAI/kogen-build" at "v0.0.0-20270101183117-628057965997" and go mod tidy leaves no diff
    And pin-kogen-build-62805796: go "build" passes for "./..."
    And pin-kogen-build-62805796: go "vet" passes for "./..."
