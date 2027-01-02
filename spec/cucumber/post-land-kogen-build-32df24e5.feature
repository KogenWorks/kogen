Feature: Kogen tests pass with the landed kogen-build
  This feature pins a temporary copy of the checkout to kogen-build 32df24e566a5
  and runs the tests that failed after it landed. The checkout keeps its own pin.

  Scenario: The failing Go tests pass with kogen-build 32df24e566a5
    Given post-land-kogen-build-32df24e5: a copy of this checkout pinned to kogen-build v0.0.0-20270102101345-32df24e566a5
    Then post-land-kogen-build-32df24e5: the Go test TestKnowledgeStudioRules/prose_request_as_intent passes there
    And post-land-kogen-build-32df24e5: the Go test TestProtectedFileEditsE2E/manifest_and_lockfile_one_cycle passes there
    And post-land-kogen-build-32df24e5: the Go test TestProtectedFileEditsE2E/go_module_pin_move passes there
    And post-land-kogen-build-32df24e5: the Go test TestProtectedFileEditsE2E/go_module_breaking_pin_move passes there

  Scenario: The failing specification scenarios pass with kogen-build 32df24e566a5
    Given post-land-kogen-build-32df24e5: a copy of this checkout pinned to kogen-build v0.0.0-20270102101345-32df24e566a5
    And post-land-kogen-build-32df24e5: the release archive is built there
    Then post-land-kogen-build-32df24e5: these specification scenarios pass there:
      | The generated bridge shapes and builds in a checkout with spaces                                    |
      | Only a current approval can be built                                                                |
      | The lock an earlier Kogen left for a Build that is no longer running is removed                     |
      | A killed Build leaves no lock behind and the next Build proceeds without a notice                   |
      | A check that already fails before any edit is named at Build start and passes once the Build lands  |
      | After a Build without a commit, the next build waits for the caller to handle the edits             |
    And post-land-kogen-build-32df24e5: these specification scenarios pass there:
      | The builder starts directly with the approved Intent and project context                            |
      | Completed builder and independent reviewer windows reset locally                                    |
      | Shell results include stderr, and several streamed calls run in order                               |
      | Default shell calls remain unbounded                                                                |
      | A command that asks for input fails at once instead of waiting                                      |
      | The builder runs a dev server in the background, reads it and stops it; nothing survives the Build  |
    And post-land-kogen-build-32df24e5: these specification scenarios pass there:
      | Progress goes to stderr and the result to stdout                                                    |
      | Project commands can run Kogen's own Quint through KOGEN_NODE and KOGEN_QUINT                       |
      | Fresh Build appends lower-authority diagnostic data without replacing current rules                 |
      | One approved staged Intent keeps the builder until whole delivery                                   |
      | The Claude Code executor produces the candidate and Kogen's own review and single commit land it    |
