Feature: The dev server scenario with kogen-build 5a60c4fb

  Scenario: The dev-server scenario passes with kogen-build 5a60c4fb when the server starts slowly
    Given post-land-kogen-build-5a60c4fb: a copy of the checkout uses kogen-build "v0.0.0-20261230124831-5a60c4fb1022"
    And post-land-kogen-build-5a60c4fb: a release is packaged from that copy
    Then post-land-kogen-build-5a60c4fb: "go build ./..." passes in that copy
    And post-land-kogen-build-5a60c4fb: "go vet ./..." passes in that copy
    And post-land-kogen-build-5a60c4fb: the product scenario "The builder runs a dev server in the background, reads it and stops it; nothing survives the Build" passes with that release and a slow-starting dev server
