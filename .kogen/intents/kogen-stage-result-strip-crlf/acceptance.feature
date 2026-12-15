Feature: Record clean stage results from CRLF output
  This feature exercises the stage stdout-to-JSON path with the goose-labels-go Build reproduction and its diagnostic variants.
  The original reproduction on main (88d39f61), using go test -v -run TestReproCRLFStageResult . in cli/, reported the old failure:
  CRLF build result broken: map[string]interface {}{"code":interface {}(nil), "exit":0, "next":"Next: kogen intent build goose-labels-go\r", "outcome":"ok", "schema":1, "seconds":0, "slug":"goose-labels-go", "stage":"build"}

  Scenario: Record exact fields regardless of line ending
    Given kogen-stage-result-strip-crlf: Build goose-labels-go prints Next: and SHA-256: with these values:
      | next                                    | card_sha256                                                      |
      | Next: kogen intent build goose-labels-go | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef |
    And kogen-stage-result-strip-crlf: the Build fixtures have these terminal lines and run commits:
      | name    | exit | terminal                                                  | commit                                   | later output             |
      | landed  | 0    | landed goose-labels-go 7a7a7a7a (Build 1a2b3c4d)           | 7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a |                          |
      | failed  | 1    | failed goose-labels-go: no_progress (Build 1a2b3c4d)        |                                          |   checks: tests passed   |
      | stopped | 130  | stopped goose-labels-go: interrupted (Build 1a2b3c4d)      |                                          |   checks: tests passed   |
      | last    | 1    |   checks: tests passed                                    |                                          |                          |
    When kogen-stage-result-strip-crlf: each Build records its result with CRLF, LF, and no final newline
    Then kogen-stage-result-strip-crlf: every ending produces these exact JSON fields:
      | name    | outcome | build_id | commit                                   | card_sha256                                                      | next                                    | line                                                |
      | landed  | ok      | 1a2b3c4d | 7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a7a | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef | Next: kogen intent build goose-labels-go |                                                     |
      | failed  | failed  | 1a2b3c4d |                                          | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef | Next: kogen intent build goose-labels-go | failed goose-labels-go: no_progress (Build 1a2b3c4d)   |
      | stopped | stopped | 1a2b3c4d |                                          | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef | Next: kogen intent build goose-labels-go | stopped goose-labels-go: interrupted (Build 1a2b3c4d) |
      | last    | failed  |          |                                          | 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef | Next: kogen intent build goose-labels-go | checks: tests passed                                |
