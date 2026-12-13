Feature: Isolate the installed baseline fixture from unrelated tools

  Scenario: A changing unrelated Mix does not affect the installed baseline fixture
    Given isolate-installed-baseline-tools: a Mix probe printing Mix 2 on branch trial-two and Mix 1 elsewhere is first on PATH
    When isolate-installed-baseline-tools: the installed baseline fixture runs from the repository tests
    Then isolate-installed-baseline-tools: the fixture passes and the Mix probe was never called

  Scenario: The original fixture still fails under the same changing Mix
    Given isolate-installed-baseline-tools: a Mix probe printing Mix 2 on branch trial-two and Mix 1 elsewhere is first on PATH
    When isolate-installed-baseline-tools: the original installed baseline fixture runs from its recorded copy
    Then isolate-installed-baseline-tools: the fixture fails at its second-run reuse assertion and the Mix probe was called

  Scenario: Both installed baseline tests are preserved
    When isolate-installed-baseline-tools: the tests of the buildprogram package are listed
    Then isolate-installed-baseline-tools: TestBaselinePackagingIsolation and TestBaselinePerBaseInstalled are both listed

  Scenario: Every original assertion of the fixture is kept
    Then isolate-installed-baseline-tools: the candidate fixture keeps every original assertion line

  Scenario: The change is test-only and leaves the shared helpers alone
    Then isolate-installed-baseline-tools: only test files of the buildprogram package outside its shared helpers differ from HEAD
