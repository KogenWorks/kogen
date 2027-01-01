Feature: kogen builds against kogen-executor 1ffcf37a

  Scenario: the pin and its checksums are kogen-executor 1ffcf37a and the module builds
    Given pin-kogen-executor-1ffcf37a: the Go module in "cli"
    Then pin-kogen-executor-1ffcf37a: go.mod requires "github.com/KogenAI/kogen-executor" at "v0.0.0-20270101203713-1ffcf37a7156"
    And pin-kogen-executor-1ffcf37a: go.sum has the line "github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156 h1:KNAbPC3m5kvfr7xNPFTqa1Y0v0OEQXWhRQINucwy5ps="
    And pin-kogen-executor-1ffcf37a: go.sum has the line "github.com/KogenAI/kogen-executor v0.0.0-20270101203713-1ffcf37a7156/go.mod h1:WGMP4rLO/MzJEZm2XPKuoNXJoBzJtutrKl57AIGAiBo="
    And pin-kogen-executor-1ffcf37a: "go mod tidy -diff" succeeds
    And pin-kogen-executor-1ffcf37a: "go build ./..." succeeds
    And pin-kogen-executor-1ffcf37a: "go vet ./..." succeeds
