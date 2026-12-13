Feature: Keep the selected Erlang first on the ex-app fixture PATH

  Scenario: The selected Mix and Erlang win over system ones that share Python's directory
    Given acceptance-preserve-selected-erlang: the "selected" tool layout
    When acceptance-preserve-selected-erlang: the fixture world resolves its programs
    Then acceptance-preserve-selected-erlang: the world resolves
      """
      erl=otp-29
      mix=selected-mix otp-29
      python3=wrapper-python
      kogen-util=system-util
      """
    And acceptance-preserve-selected-erlang: the wrong-runtime control resolves
      """
      erl=otp-27
      mix=system-mix otp-27
      python3=wrapper-python
      kogen-util=system-util
      """

  Scenario: A system directory that holds both Python and the Elixir tools keeps the Python wrapper first
    Given acceptance-preserve-selected-erlang: the "shared" tool layout
    When acceptance-preserve-selected-erlang: the fixture world resolves its programs
    Then acceptance-preserve-selected-erlang: the world resolves
      """
      erl=otp-27
      mix=system-mix otp-27
      python3=wrapper-python
      kogen-util=system-util
      """

  Scenario: A tool override still precedes the selected runtime
    Given acceptance-preserve-selected-erlang: the "override" tool layout
    When acceptance-preserve-selected-erlang: the fixture world resolves its programs
    Then acceptance-preserve-selected-erlang: the world resolves
      """
      erl=override-erl
      mix=selected-mix override-erl
      python3=wrapper-python
      kogen-util=system-util
      """

  Scenario: A hidden program stays hidden while the selected runtime wins
    Given acceptance-preserve-selected-erlang: the "hidden" tool layout
    When acceptance-preserve-selected-erlang: the fixture world resolves its programs
    Then acceptance-preserve-selected-erlang: the world resolves
      """
      erl=otp-29
      mix=missing
      python3=wrapper-python
      kogen-util=system-util
      """

  Scenario: A non-Elixir fixture does not receive the selected runtime
    Given acceptance-preserve-selected-erlang: the "plain" tool layout
    When acceptance-preserve-selected-erlang: the fixture world resolves its programs
    Then acceptance-preserve-selected-erlang: the world resolves
      """
      erl=otp-27
      mix=system-mix otp-27
      python3=wrapper-python
      kogen-util=system-util
      """
