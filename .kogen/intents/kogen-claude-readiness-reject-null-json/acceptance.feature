Feature: Reject non-object Claude auth status

  Scenario: Null is invalid auth status, not a sign-in diagnosis
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      null
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      fail models - claude-code: auth status returned invalid JSON
        fix: retry kogen init
      """

  Scenario: Array is invalid auth status
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      []
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      fail models - claude-code: auth status returned invalid JSON
        fix: retry kogen init
      """

  Scenario Outline: <kind> is invalid auth status
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      <response>
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      fail models - claude-code: auth status returned invalid JSON
        fix: retry kogen init
      """

    Examples:
      | kind    | response |
      | String  | "text"   |
      | Number  | 42       |
      | Boolean | true     |

  Scenario: An object followed by another token is invalid auth status
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      {"loggedIn":true,"authMethod":"claude.ai"} null
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      fail models - claude-code: auth status returned invalid JSON
        fix: retry kogen init
      """

  Scenario: A valid subscription object keeps models ready
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      {"loggedIn":true,"authMethod":"claude.ai","apiProvider":"firstParty"}
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      ok models - shape, build, review ready
      """

  Scenario: A valid logged-out object keeps the sign-in diagnosis and fix
    Given kogen-claude-readiness-reject-null-json: a pinned managed Claude Code without a stored token returns successful auth status:
      """
      {"loggedIn":false}
      """
    When kogen-claude-readiness-reject-null-json: the readiness report is rendered
    Then kogen-claude-readiness-reject-null-json: the complete models report is:
      """
      fail models - claude-code: no stored token and no claude.ai subscription sign-in
        fix: kogen provider login claude-code
      """
