Feature: The README says what Kogen is for
  This feature reads README.md and docs/ in the checkout.

  Scenario: The introduction names the problem and lists what Kogen does
    Then readme-says-what-kogen-is-for: the introduction is one sentence containing "coding agent", then 4 to 6 list items
    And readme-says-what-kogen-is-for: the introduction links to "https://kogen.dev"

  Scenario: The first section draws the components
    Then readme-says-what-kogen-is-for: the one mermaid block is a flowchart in the first "##" section
    And readme-says-what-kogen-is-for: the diagram nodes are exactly:
      | kogen              |
      | kogen-setup        |
      | kogen-shaping      |
      | kogen-build        |
      | kogen-verification |
      | kogen-review       |
      | kogen-coordinator  |
      | kogen-executor     |
      | kogen-loop         |
      | kogen-canon        |
      | kogen-doctor       |
      | kogen-context      |
      | kogen_credo        |
      | Kogen Studio       |
    And readme-says-what-kogen-is-for: the diagram click lines are exactly:
      | kogen              | https://github.com/KogenWorks/kogen              |
      | kogen-setup        | https://github.com/KogenWorks/kogen-setup        |
      | kogen-shaping      | https://github.com/KogenWorks/kogen-shaping      |
      | kogen-build        | https://github.com/KogenWorks/kogen-build        |
      | kogen-verification | https://github.com/KogenWorks/kogen-verification |
      | kogen-review       | https://github.com/KogenWorks/kogen-review       |
      | kogen-coordinator  | https://github.com/KogenWorks/kogen-coordinator  |
      | kogen-executor     | https://github.com/KogenWorks/kogen-executor     |
      | kogen-loop         | https://github.com/KogenWorks/kogen-loop         |
      | kogen-canon        | https://github.com/KogenWorks/kogen-canon        |
      | kogen-doctor       | https://github.com/KogenWorks/kogen-doctor       |
      | kogen-context      | https://github.com/KogenWorks/kogen-context      |
      | kogen_credo        | https://github.com/KogenWorks/kogen_credo        |
    And readme-says-what-kogen-is-for: the diagram edges are exactly:
      | from        | to                 | style  | label    |
      | kogen       | kogen-setup        | solid  |          |
      | kogen       | kogen-shaping      | solid  |          |
      | kogen       | kogen-build        | solid  |          |
      | kogen-build | kogen-verification | solid  |          |
      | kogen-build | kogen-review       | solid  |          |
      | kogen       | shared libraries   | solid  |          |
      | kogen       | kogen-canon        | dotted | optional |
      | kogen       | Kogen Studio       | dotted | optional |
    And readme-says-what-kogen-is-for: the diagram groups are exactly:
      | group            | member            |
      | shared libraries | kogen-coordinator |
      | shared libraries | kogen-executor    |
      | shared libraries | kogen-loop        |
      | standalone       | kogen-doctor      |
      | standalone       | kogen-context     |
      | standalone       | kogen_credo       |

  Scenario: The table below the diagram gives each component's role and link
    Then readme-says-what-kogen-is-for: the table below the diagram has exactly one row for each of these components:
      | name               | role                                             | url                                              |
      | kogen              | the `kogen` command; assembles pinned components | https://github.com/KogenWorks/kogen              |
      | kogen-setup        | `kogen init` configures a project                | https://github.com/KogenWorks/kogen-setup        |
      | kogen-shaping      | turns a request into an Intent; approval         | https://github.com/KogenWorks/kogen-shaping      |
      | kogen-build        | runs an approved Intent through to commit        | https://github.com/KogenWorks/kogen-build        |
      | kogen-verification | runs checks, scenarios, models; records evidence | https://github.com/KogenWorks/kogen-verification |
      | kogen-review       | independent review and repair                    | https://github.com/KogenWorks/kogen-review       |
      | kogen-coordinator  | project and Intent state, Git operations         | https://github.com/KogenWorks/kogen-coordinator  |
      | kogen-executor     | execution contracts, backend adapters            | https://github.com/KogenWorks/kogen-executor     |
      | kogen-loop         | agent loop library and CLI                       | https://github.com/KogenWorks/kogen-loop         |
      | kogen-canon        | rules and checks per stack                       | https://github.com/KogenWorks/kogen-canon        |
      | kogen-doctor       | standalone review for faults checks miss         | https://github.com/KogenWorks/kogen-doctor       |
      | kogen-context      | standalone code search CLI for agents            | https://github.com/KogenWorks/kogen-context      |
      | kogen_credo        | Credo checks for Elixir projects                 | https://github.com/KogenWorks/kogen_credo        |
    And readme-says-what-kogen-is-for: README.md links to no "factory, studio, kogen-tasks" repository under "KogenWorks, KogenAI"

  Scenario: The Quickstart is one terminal transcript and the rest of the README stays
    Then readme-says-what-kogen-is-for: the "Quickstart" section has one code block, exactly:
      """
      $ kogen init
      Initialized Kogen in <path>
      Checks: tests
      $ kogen intent shape <slug> request.md
      Scenarios: 5 (4 fail now, 1 pass now)
      Next: kogen intent approve <slug>
      $ kogen intent approve <slug>          # prints the card and a hash
      $ kogen intent approve <slug> <sha256>
      Next: kogen intent build <slug>
      $ kogen intent build <slug>
      kogen: verifying (pass 1)
      kogen: review 1: approve, 0 blocking
      landed <slug> 03c89ee0 (Build e9acffc6)
        checks: acceptance 5/5, model not applicable, tests passed
        review: approved
      """
    And readme-says-what-kogen-is-for: every non-blank line of that block not starting with "$ " occurs in "docs/getting-started.md"
    And readme-says-what-kogen-is-for: the "Quickstart" section text outside the code block names "kogen provider login chatgpt"
    And readme-says-what-kogen-is-for: README.md has fewer than 160 lines
    And readme-says-what-kogen-is-for: README.md keeps these lines:
      | curl -fsSL https://get.kogen.dev \| sh                          |
      | brew trust kogenworks/tap && brew install kogenworks/tap/kogen   |
      | Platforms: macOS arm64, macOS x86-64, Linux x86-64 and Linux arm64. |
    And readme-says-what-kogen-is-for: README.md keeps these texts:
      | Homebrew 7                                                             |
      | macOS arm64                                                            |
      | macOS x86-64                                                           |
      | Linux x86-64                                                           |
      | Linux arm64                                                            |
      | not signed in                                                          |
      | make changes through `kogen intent shape`, `approve` and `build`       |
      | kogen intent build                                                     |
      | docs/                                                                  |
      | spec/                                                                  |
      | ](https://kogen.dev/get-started/)                                      |
      | ](docs/getting-started.md)                                             |
      | ](docs/configuration.md)                                               |
      | ](docs/providers.md)                                                   |
      | ](docs/troubleshooting.md)                                             |
      | ](docs/testing-rules.md)                                               |
      | ](https://github.com/KogenWorks/kogen/tree/main/spec)                  |
    And readme-says-what-kogen-is-for: README.md does not contain "brew install KogenAI/tap/kogen"
    And readme-says-what-kogen-is-for: README.md does not contain "kogen doctor"
    And readme-says-what-kogen-is-for: every relative link in README.md and docs resolves
