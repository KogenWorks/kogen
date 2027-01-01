Feature: Ignore .kogen/runs/ directory
  This feature updates .gitignore so that .kogen/runs/ is ignored immediately
  after .kogen/local/, while keeping .kogen/intents/ unchanged in cli/ and docs/.

  Scenario: .kogen/runs/ is listed immediately after .kogen/local/ in .gitignore
    Given kogen-spec-only-migrate-runs: the repository has a ".gitignore" file
    Then kogen-spec-only-migrate-runs: ".gitignore" contains ".kogen/runs/" on the line immediately after ".kogen/local/"

  Scenario: Git ignores files under .kogen/runs/
    Given kogen-spec-only-migrate-runs: the repository has a ".gitignore" file
    Then kogen-spec-only-migrate-runs: Git ignores ".kogen/runs/example.json" using ".gitignore"
