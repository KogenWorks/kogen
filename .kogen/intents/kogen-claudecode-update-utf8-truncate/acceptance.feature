Feature: Preserve UTF-8 in Claude Code update refusals
  The snippet in a malformed latest response is limited to 40 runes, not 40 bytes.

  Scenario: Quote malformed latest responses at the rune boundary and accept versions
    Given kogen-claudecode-update-utf8-truncate: these successful latest endpoint responses
      """json
      [
        {"name":"reported-split","body":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaééé","snippet":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaé..."},
        {"name":"exactly-40-multibyte","body":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaé","snippet":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaé"},
        {"name":"39-ascii","body":"  012345678901234567890123456789012345678\n","snippet":"012345678901234567890123456789012345678"},
        {"name":"40-ascii","body":"  0123456789012345678901234567890123456789\n","snippet":"0123456789012345678901234567890123456789"},
        {"name":"41-ascii","body":"0123456789012345678901234567890123456789X","snippet":"0123456789012345678901234567890123456789..."},
        {"name":"version","body":"2.1.319","version":"2.1.319"}
      ]
      """
    Then kogen-claudecode-update-utf8-truncate: the lookup returns exactly the specified version or refusal for each response
