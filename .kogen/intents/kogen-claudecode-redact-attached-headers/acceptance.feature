Feature: Redact secrets in attached curl headers
  This feature checks the command recorded in Claude Code tool arguments. The curl strings are not executed.

  Scenario: Redact attached short Authorization
    Given kogen-claudecode-redact-attached-headers: a tool command
      """
      curl -HAuthorization:Bearer\ topsecret123 https://example.com
      """
    Then kogen-claudecode-redact-attached-headers: the logged command equals
      """
      curl -HAuthorization:[redacted] https://example.com
      """

  Scenario: Redact equals-attached long Authorization
    Given kogen-claudecode-redact-attached-headers: a tool command
      """
      curl --header=Authorization:Bearer\ topsecret123 https://example.com
      """
    Then kogen-claudecode-redact-attached-headers: the logged command equals
      """
      curl --header=Authorization:[redacted] https://example.com
      """

  Scenario: Redact the entire attached API key value
    Given kogen-claudecode-redact-attached-headers: a tool command
      """
      curl -HX-Api-Key:first\ second https://example.com
      """
    Then kogen-claudecode-redact-attached-headers: the logged command equals
      """
      curl -HX-Api-Key:[redacted] https://example.com
      """

  Scenario: Preserve the attached Accept header
    Given kogen-claudecode-redact-attached-headers: a tool command
      """
      curl -HAccept:application/json https://example.com
      """
    Then kogen-claudecode-redact-attached-headers: the logged command equals
      """
      curl -HAccept:application/json https://example.com
      """

  Scenario: Preserve the attached User-Agent header and its escaped space
    Given kogen-claudecode-redact-attached-headers: a tool command
      """
      curl -HUser-Agent:my\ agent https://example.com
      """
    Then kogen-claudecode-redact-attached-headers: the logged command equals
      """
      curl -HUser-Agent:my\ agent https://example.com
      """
