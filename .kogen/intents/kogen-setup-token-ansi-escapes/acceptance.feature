Feature: Protect setup-token output from ANSI escapes

  Scenario: The token screen receives the marker with escape sequences inserted between its characters, including when the marker spans multiple writes. Outcome: The output ends before `Your OAuth token` and contains no following fake OAuth token; this rejects implementations that detect only an uninterrupted raw-byte marker or only detect it within one write.
    Then kogen-setup-token-ansi-escapes: the token screen forwards exactly the expected output for each sequence of writes
      """json
      {
        "inputs": [
          ["Open the browser.\nYo\u001b[1mur OAu\u001b[0mth token:\n  fake-token_123\n"],
          ["Open the browser.\nYo\u001b[", "1mur OA", "uth to\u001b[0mken:\n  fake-", "token_123\n"]
        ],
        "expected": ["Open the browser.\n", "Open the browser.\n"]
      }
      """

  Scenario: Token parsing receives a setup message containing ANSI nF escapes and DCS or APC control strings terminated by ST. Outcome: Parsing returns the intact, trimmed fake OAuth token; this rejects implementations that leave these sequences in the parsed text or remove adjacent token characters.
    Then kogen-setup-token-ansi-escapes: the parser returns exactly the expected token for each setup message
      """json
      {
        "inputs": [
          ["Your OAuth token:\n  fa\u001b(Bke-\u001bP$qm\u001b\\token_123 \t\n"],
          ["Your OAuth token:\n\tfake\u001b F-to\u001b_hidden\u001b\\ken_123  \n"],
          ["Your OAuth token:\n  fake-\u001bXhidden\u001b\\token\u001b^hidden\u001b\\_123 \n"]
        ],
        "expected": ["fake-token_123", "fake-token_123", "fake-token_123"]
      }
      """
