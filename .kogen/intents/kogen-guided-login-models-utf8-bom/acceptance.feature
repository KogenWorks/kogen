Feature: Update the Build role in a UTF-8 BOM-prefixed lineup
  This feature exercises the lineup rewrite used by guided QwenCloud login, without starting a login or contacting a provider.

  Scenario: Replace an existing Build role
    Given kogen-guided-login-models-utf8-bom: a lineup file beginning with a UTF-8 BOM followed by
      """
      models:
        shape:
          provider: chatgpt
          model: gpt-6.1-sol
          effort: low
        build:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: high
        review:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: medium
      """
    Then kogen-guided-login-models-utf8-bom: setting Build with base URL "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1" returns the following loadable lineup
      """
      models:
        shape:
          provider: chatgpt
          model: gpt-6.1-sol
          effort: low
        build:
          provider: openai-compatible
          model: qwen4-max
          effort: high
          base_url: https://token-plan.maas.qwencloudapi.com/compatible-mode/v1
        review:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: medium
      """

  Scenario: Insert a missing Build role
    Given kogen-guided-login-models-utf8-bom: a lineup file beginning with a UTF-8 BOM followed by
      """
      models:
        shape:
          provider: chatgpt
          model: gpt-6.1-sol
          effort: low
        review:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: medium
      """
    Then kogen-guided-login-models-utf8-bom: setting Build with base URL "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1" returns the following loadable lineup
      """
      models:
        shape:
          provider: chatgpt
          model: gpt-6.1-sol
          effort: low
        review:
          provider: chatgpt
          model: gpt-6.1-terra
          effort: medium
        build:
          provider: openai-compatible
          model: qwen4-max
          effort: high
          base_url: https://token-plan.maas.qwencloudapi.com/compatible-mode/v1
      """

  Scenario: Refuse an inline models mapping
    Given kogen-guided-login-models-utf8-bom: a lineup file beginning with a UTF-8 BOM followed by
      """
      models: {shape: {model: a}}
      """
    Then kogen-guided-login-models-utf8-bom: setting Build with base URL "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1" returns errUnsupportedLineup

  Scenario: Refuse a non-empty file without models
    Given kogen-guided-login-models-utf8-bom: a lineup file beginning with a UTF-8 BOM followed by
      """
      other: 1
      """
    Then kogen-guided-login-models-utf8-bom: setting Build with base URL "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1" returns errUnsupportedLineup
