Feature: Review scenarios fit the new review source
  This feature runs the three review-source scenarios of the living spec in a scratch copy of Kogen.

  Scenario: The three review scenarios pass with the component versions Kogen has now
    Given review-scenarios-fit-both-kogen-builds: a scratch copy of Kogen with its component versions
    When review-scenarios-fit-both-kogen-builds: the scratch copy is packaged
    Then review-scenarios-fit-both-kogen-builds: these scenarios pass in the scratch copy:
      | feature                                       | scenario                                                                                         |
      | spec/features/06-reviewing.feature            | Oversized initial source remains complete and must reach the independent reviewer before approval |
      | spec/features/06-reviewing.feature            | Altered pinned review source refuses before another tool or approval                             |
      | spec/features/claude-code-full-lineup.feature | Every hash-bound review source part is delivered completely before approval                      |

  Scenario: The three review scenarios pass with kogen-build 3ac8e1f6b1f3
    Given review-scenarios-fit-both-kogen-builds: a scratch copy of Kogen with its component versions
    And review-scenarios-fit-both-kogen-builds: the scratch copy takes kogen-build "3ac8e1f6b1f3"
    When review-scenarios-fit-both-kogen-builds: the scratch copy is packaged
    Then review-scenarios-fit-both-kogen-builds: these scenarios pass in the scratch copy:
      | feature                                       | scenario                                                                                         |
      | spec/features/06-reviewing.feature            | Oversized initial source remains complete and must reach the independent reviewer before approval |
      | spec/features/06-reviewing.feature            | Altered pinned review source refuses before another tool or approval                             |
      | spec/features/claude-code-full-lineup.feature | Every hash-bound review source part is delivered completely before approval                      |

  Scenario: The suite check and Kogen's component versions stay as they are
    Then review-scenarios-fit-both-kogen-builds: the configured check "suite" runs "sh test/suite.sh"
    And review-scenarios-fit-both-kogen-builds: the file "cli/go.mod" has SHA-256 "ff2d4d7da9334e17ce2cc2123288533b0e03c26d8d3427441a21e8226ad690c1"
    And review-scenarios-fit-both-kogen-builds: the file "cli/go.sum" has SHA-256 "e33bc2dfa8d227c33ed918c94e75b6f39a6c75e0be49054f5036ef66f2c07b12"
