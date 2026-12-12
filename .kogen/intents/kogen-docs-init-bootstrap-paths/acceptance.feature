Feature: Document the three repository states kogen init handles

  Scenario: The getting-started guide describes a truly empty repository
    Then kogen-docs-init-bootstrap-paths: step 3 of the getting-started guide has a paragraph containing these phrases
      | empty Git repository |
      | no commits |
      | no uncommitted files |
      | configuration-only |
      | Initial commit |

  Scenario: The getting-started guide describes an unborn repository with uncommitted files
    Then kogen-docs-init-bootstrap-paths: step 3 of the getting-started guide has a paragraph containing these phrases
      | unborn repository |
      | uncommitted files |
      | environment/no_commits |
      | exit 3 |

  Scenario: The getting-started guide describes a repository with an existing commit
    Then kogen-docs-init-bootstrap-paths: step 3 of the getting-started guide has a paragraph containing these phrases
      | existing commit |
      | separate |
      | Add Kogen configuration |

  Scenario: The getting-started guide does not make an existing commit the only starting point
    Then kogen-docs-init-bootstrap-paths: line 3 of the getting-started guide does not ask for a committed tree

  Scenario: The troubleshooting guide explains the no_commits refusal before a command can run
    Then kogen-docs-init-bootstrap-paths: the no_commits troubleshooting subsection contains these phrases
      | unborn repository |
      | uncommitted files |
      | exit 3 |
      | kogen init |
    And kogen-docs-init-bootstrap-paths: the no_commits troubleshooting subsection has a code block line starting with "environment/no_commits:"
    And kogen-docs-init-bootstrap-paths: the no_commits troubleshooting subsection has a code block line starting with "git add -A && git commit -m \"Initial commit\""
