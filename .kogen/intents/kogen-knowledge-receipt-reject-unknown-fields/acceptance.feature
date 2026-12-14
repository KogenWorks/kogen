Feature: Reject malformed knowledge receipts

  Scenario: Reject an unknown receipt field
    Then kogen-knowledge-receipt-reject-unknown-fields: approve with a saved receipt modified by adding member "\"extra\":\"unexpected\"" returns "knowledge receipt does not match the dispatch"

  Scenario: Reject trailing JSON after the receipt
    Then kogen-knowledge-receipt-reject-unknown-fields: approve with a saved receipt modified by appending "{}" returns "knowledge receipt does not match the dispatch"

  Scenario: Accept a saved receipt on approve
    Then kogen-knowledge-receipt-reject-unknown-fields: approve with an unmodified saved receipt succeeds

  Scenario: Accept a saved receipt on build
    Then kogen-knowledge-receipt-reject-unknown-fields: build with an unmodified saved receipt succeeds

  Scenario: Accept a saved receipt on resume
    Then kogen-knowledge-receipt-reject-unknown-fields: resume with an unmodified saved receipt succeeds
