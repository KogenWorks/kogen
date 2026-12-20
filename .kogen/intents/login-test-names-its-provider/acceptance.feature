Feature: Name chatgpt in the ChatGPT login consumer test
  This feature verifies that TestLoginSignsInToChatGPTThroughTheRedirectFunc passes
  with the bundled Loop while asking RequireLogin about chatgpt, and that no Go test
  file under cli/consumes/kogen-loop passes RequireLogin a role without a provider name.

  Scenario: ChatGPT login consumer test passes and checks chatgpt
    Given login-test-names-its-provider: the repository checkout
    When login-test-names-its-provider: I run "TestLoginSignsInToChatGPTThroughTheRedirectFunc" in package "./consumes/kogen-loop"
    Then login-test-names-its-provider: the named Go test passes
    And login-test-names-its-provider: "TestLoginSignsInToChatGPTThroughTheRedirectFunc" in "cli/consumes/kogen-loop/provider_login_test.go" calls RequireLogin naming "chatgpt"

  Scenario: No kogen-loop consumer test passes RequireLogin a role without a provider name
    Given login-test-names-its-provider: the repository checkout
    When login-test-names-its-provider: I inspect all Go test files under "cli/consumes/kogen-loop"
    Then login-test-names-its-provider: no RequireLogin call passes a role without a provider name
