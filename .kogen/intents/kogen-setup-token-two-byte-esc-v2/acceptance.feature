Feature: Strip two-byte ESC sequences from setup tokens

  Scenario: Strip short escapes without changing token validation
    Then kogen-setup-token-two-byte-esc-v2: the parser returns the exact token for each setup message
      """
      [
        {"name":"reported message","screen":"Your \u001b7OAuth token:\n\u001b8sk-ant-oat01-abc_123\u001bM\nStore this token securely\n","want":"sk-ant-oat01-abc_123"},

        {"name":"lower endpoint and neighbor","screen":"Your OAuth token:\nfake\u001b0-\u001b1token_123\n","want":"fake-token_123"},
        {"name":"upper endpoint and neighbor","screen":"Your OAuth token:\nfake\u001b}-\u001b~token_123\n","want":"fake-token_123"},
        {"name":"other short escapes between introducers","screen":"Your OAuth token:\nfake\u001bO-\u001bQto\u001bWk\u001bYe\u001bZn\u001b\u005c_\u001b`123\u001bc\n","want":"fake-token_123"},
        {"name":"below the short final range","screen":"Your OAuth token:\nfake-token_123\u001b/\n","want":""},
        {"name":"above the short final range","screen":"Your OAuth token:\nfake-token_123\u001b\u007f\n","want":""},

        {"name":"CSI and OSC terminated by BEL","screen":"Your OAuth token:\n  fake-\u001b[0m\r\n  token_\u001b[2K\n  123\u001b]0;title\u0007\n","want":"fake-token_123"},
        {"name":"OSC terminated by ST","screen":"Your OAuth token:\nfake-\u001b]0;title\u001b\\token_123\n","want":"fake-token_123"},
        {"name":"intermediate byte and DCS","screen":"Your OAuth token:\n  fa\u001b(Bke-\u001bP$qm\u001b\\token_123 \t\n","want":"fake-token_123"},
        {"name":"DCS with an escape in its payload","screen":"Your OAuth token:\n  fake-\u001bPabc\u001bXdef\u001b\\token_123\n","want":"fake-token_123"},
        {"name":"SOS, PM and APC","screen":"Your OAuth token:\n  fake-\u001bXhidden\u001b\\to\u001b^hidden\u001b\\ken\u001b_hidden\u001b\\_123\n","want":"fake-token_123"},

        {"name":"disallowed character","screen":"Your OAuth token:\n  fake-token_123!\n","want":""},
        {"name":"disallowed character after valid short escape","screen":"Your OAuth token:\n  fake-token\u001b8_123!\n","want":""},
        {"name":"incomplete CSI","screen":"Your OAuth token:\n  fake-token_123\u001b[\n","want":""},
        {"name":"incomplete OSC","screen":"Your OAuth token:\n  fake-token_123\u001b]\n","want":""},
        {"name":"incomplete DCS","screen":"Your OAuth token:\n  fake-token_123\u001bP\n","want":""},
        {"name":"incomplete SOS","screen":"Your OAuth token:\n  fake-token_123\u001bX\n","want":""},
        {"name":"incomplete PM","screen":"Your OAuth token:\n  fake-token_123\u001b^\n","want":""},
        {"name":"incomplete APC","screen":"Your OAuth token:\n  fake-token_123\u001b_\n","want":""}
      ]
      """
