Feature: Redact dotted secret names in tool commands

  Scenario: Redact only secret values for dotted flags and pairs
    Then kogen-redact-dotted-secret-names: tool command summaries match exactly
      | input                                                                   | summary                                                          |
      | curl --auth.token mysecretvalue123 -d '{"api.key": "anothersecret456"}'   | curl --auth.token [redacted] -d '{"api.key": "[redacted]"}'        |
      | curl --api.key examplevalue                                              | curl --api.key [redacted]                                        |
      | auth.token: examplevalue                                                 | auth.token: [redacted]                                          |
      | --log.level info                                                         | --log.level info                                                |
      | "app.name": "demo"                                                       | "app.name": "demo"                                              |
