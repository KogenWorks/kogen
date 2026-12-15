Feature: Normalize guided login lineup rewrites to LF
  This feature calls the real lineup rewrite without starting a login or contacting a provider.
  The reproduction on 704aaf6 exercised cli/login_guided.go:221-297 with this call:
  withBuildRole("models:\r\n  shape:\r\n    provider: chatgpt\r\n", "https://example.com/v1")
  The reported mixed-ending output began: "models:\r\n  shape:\r\n    provider: chatgpt\r\n  build:\n    provider: openai-compatible\n..."

  Scenario: Reproduce the reported CRLF insertion
    Given kogen-guided-login-normalize-crlf-models: this models.yaml in "CRLF" format
      """
      models:
        shape:
          provider: chatgpt
      """
    Then kogen-guided-login-normalize-crlf-models: setting Build at "https://example.com/v1" returns this exact LF text
      """
      models:
        shape:
          provider: chatgpt
        build:
          provider: openai-compatible
          model: qwen4-max
          effort: high
          base_url: https://example.com/v1
      """

  Scenario: Insert Build without changing the rest of the lineup
    Given kogen-guided-login-normalize-crlf-models: this models.yaml in "CRLF, LF, BOM+LF, BOM+CRLF" format
      """
      # Team lineup
      models: # Keep this header
          shape:
            provider: chatgpt
            model: gpt-6.1-sol
            effort: low

          # Review stays independent
          review:
            provider: chatgpt
            model: gpt-6.1-terra
            effort: medium
      """
    Then kogen-guided-login-normalize-crlf-models: setting Build at "https://example.com/v1" returns this exact loadable LF text
      """
      # Team lineup
      models: # Keep this header
          shape:
            provider: chatgpt
            model: gpt-6.1-sol
            effort: low

          # Review stays independent
          review:
            provider: chatgpt
            model: gpt-6.1-terra
            effort: medium
          build:
            provider: openai-compatible
            model: qwen4-max
            effort: high
            base_url: https://example.com/v1
      """

  Scenario: Replace Build without changing the rest of the lineup
    Given kogen-guided-login-normalize-crlf-models: this models.yaml in "CRLF, LF, BOM+LF, BOM+CRLF" format
      """
      # Team lineup
      models: # Keep this header
          shape:
            provider: chatgpt
            model: gpt-6.1-sol
            effort: low
          build:
            provider: chatgpt
            model: gpt-6.1-terra
            effort: high

          # Review stays independent
          review:
            provider: chatgpt
            model: gpt-6.1-terra
            effort: medium
      """
    Then kogen-guided-login-normalize-crlf-models: setting Build at "https://example.com/v1" returns this exact loadable LF text
      """
      # Team lineup
      models: # Keep this header
          shape:
            provider: chatgpt
            model: gpt-6.1-sol
            effort: low
          build:
            provider: openai-compatible
            model: qwen4-max
            effort: high
            base_url: https://example.com/v1

          # Review stays independent
          review:
            provider: chatgpt
            model: gpt-6.1-terra
            effort: medium
      """
