Feature: Pin kogen-coordinator

  Scenario: The CLI builds and vets with kogen-coordinator 17d5b4544c2e
    Given pin-kogen-coordinator-17d5b454: the Go module in "cli"
    Then pin-kogen-coordinator-17d5b454: go.mod requires "github.com/KogenAI/kogen-coordinator" at "v0.0.0-20270101210550-17d5b4544c2e"
    And pin-kogen-coordinator-17d5b454: go.sum has the line "github.com/KogenAI/kogen-coordinator v0.0.0-20270101210550-17d5b4544c2e h1:NTgDtSKu8gbV7UjgKBAGb+oE21EGl/rbH9ZbJLVZbcI="
    And pin-kogen-coordinator-17d5b454: go.sum has the line "github.com/KogenAI/kogen-coordinator v0.0.0-20270101210550-17d5b4544c2e/go.mod h1:SR9BBvnCfFrNHnL7J3D9lCicIubivffh21/q/4TXIFk="
    And pin-kogen-coordinator-17d5b454: "go build ./..." succeeds
    And pin-kogen-coordinator-17d5b454: "go vet ./..." succeeds
