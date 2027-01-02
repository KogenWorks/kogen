Feature: kogen uses the new kogen-setup commit

  Scenario: The kogen-setup pin is moved and kogen builds and vets
    Then pin-kogen-setup-a7dc0fd3: "cli/go.mod" requires "github.com/KogenAI/kogen-setup" at "v0.0.0-20270102160623-a7dc0fd33a0f"
    And pin-kogen-setup-a7dc0fd3: "cli/go.sum" has the line "github.com/KogenAI/kogen-setup v0.0.0-20270102160623-a7dc0fd33a0f h1:i8VaaBwT4vCoqdwA20sWlg+8rwUvxxFQNplFozpw/V4="
    And pin-kogen-setup-a7dc0fd3: "cli/go.sum" has the line "github.com/KogenAI/kogen-setup v0.0.0-20270102160623-a7dc0fd33a0f/go.mod h1:Wg/EXA4xQJlQzBl8acikPDyc7THmNp3nIkNZY9n5TGs="
    And pin-kogen-setup-a7dc0fd3: "go build ./..." succeeds in "cli"
    And pin-kogen-setup-a7dc0fd3: "go vet ./..." succeeds in "cli"
