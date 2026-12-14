package claudecode

import (
	"strings"

	component "github.com/KogenAI/kogen-executor/executor/claudecode"
)

// wakeupTool is the Claude Code tool no role may use: a scheduled wakeup would continue
// the work after the round's result, which the strict stream protocol refuses. Commands are awaited
// within the round instead.
const wakeupTool = "ScheduleWakeup"

// constraintsFor is the framing of a role.
func constraintsFor(role string) string {
	switch role {
	case "shape":
		return component.ShapeConstraints
	case "review":
		return component.ReviewConstraints
	}
	return component.Constraints
}

// feedbackPreface precedes Kogen's verification feedback in rounds after the first.
const feedbackPreface = "Kogen's independent verification of your previous round:"

// maxPromptBytes is a sanity bound on the prompt, which travels over the child's stdin and so has
// no argv size limit.
const maxPromptBytes = 16 << 20

// stripEnv is every variable removed from the child's environment: API keys, tokens,
// base-URL, cloud-provider and profile routes (they outrank the subscription sign-in) and the
// nested-session variables of a Claude Code that launched Kogen (audit section A).
var stripEnv = []string{
	"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL",
	"CLAUDE_CODE_USE_BEDROCK", "CLAUDE_CODE_USE_VERTEX", "CLAUDE_CODE_USE_FOUNDRY",
	"CLAUDE_CODE_OAUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR", "CLAUDE_CODE_API_KEY_FILE_DESCRIPTOR",
	"ANTHROPIC_PROFILE",
	// Model selectors must not override Kogen's model choice or runtime configuration.
	"ANTHROPIC_MODEL", "ANTHROPIC_DEFAULT_MODEL", "ANTHROPIC_DEFAULT_OPUS_MODEL", "ANTHROPIC_DEFAULT_SONNET_MODEL",
	"ANTHROPIC_DEFAULT_HAIKU_MODEL", "ANTHROPIC_DEFAULT_FABLE_MODEL", "ANTHROPIC_SMALL_FAST_MODEL",
	"CLAUDE_CODE_SUBAGENT_MODEL", "CLAUDE_CODE_SUBAGENT_MODEL_FORCE",
	// Request shaping must come from Kogen's runtime configuration, not the parent.
	"ANTHROPIC_CUSTOM_HEADERS", "CLAUDE_CODE_EXTRA_BODY", "ANTHROPIC_UNIX_SOCKET",
	// Per-cloud routes and authentication bypasses must not select a parent route.
	"ANTHROPIC_BEDROCK_BASE_URL", "ANTHROPIC_VERTEX_BASE_URL", "ANTHROPIC_VERTEX_PROJECT_ID",
	"ANTHROPIC_FOUNDRY_BASE_URL", "ANTHROPIC_FOUNDRY_RESOURCE",
	"CLAUDE_CODE_SKIP_BEDROCK_AUTH", "CLAUDE_CODE_SKIP_VERTEX_AUTH", "CLAUDE_CODE_SKIP_FOUNDRY_AUTH",
	// Cloud credentials and credential-file/profile selectors must not be inherited,
	// even when the corresponding Claude route selector has also been stripped.
	"AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN", "AWS_SECURITY_TOKEN",
	"AWS_PROFILE", "AWS_DEFAULT_PROFILE", "AWS_SHARED_CREDENTIALS_FILE", "AWS_CONFIG_FILE",
	"AWS_WEB_IDENTITY_TOKEN_FILE", "AWS_BEARER_TOKEN_BEDROCK",
	"GOOGLE_APPLICATION_CREDENTIALS", "GOOGLE_CLOUD_ACCESS_TOKEN",
	"ANTHROPIC_FOUNDRY_API_KEY", "AZURE_CLIENT_SECRET", "AZURE_CLIENT_CERTIFICATE_PATH",
	"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION", "CLAUDE_CODE_ENTRYPOINT",
	"CLAUDE_CODE_MESSAGING_SOCKET", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_SESSION_ATTENDED",
	"CLAUDE_PID", "CLAUDE_EFFORT", "CLAUDE_CODE_EXECPATH",
	// The effort override outranks --effort; Kogen passes the configured effort explicitly.
	"CLAUDE_CODE_EFFORT_LEVEL",
	// Kogen never sets the scrub variable: with a token it makes Claude Code report mode default.
	"CLAUDE_CODE_SUBPROCESS_ENV_SCRUB",
	// Kogen's runtime has its own configuration directory (set by childEnv) and updates are
	// always disabled: an inherited value of either never reaches the child.
	"CLAUDE_CONFIG_DIR", "DISABLE_UPDATES",
	// Git repository, index, object-store and namespace selectors and configuration overrides
	// must not point the child's Git at another repository or configuration; the indexed
	// GIT_CONFIG_KEY_<n> and GIT_CONFIG_VALUE_<n> are stripEnvPrefixes.
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_COMMON_DIR", "GIT_NAMESPACE", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS",
	"GIT_CONFIG_GLOBAL", "GIT_CONFIG_SYSTEM", "GIT_CONFIG_NOSYSTEM",
	// Claude Code behaviour must come from Kogen's flags and configuration, not the parent.
	"MAX_THINKING_TOKENS", "CLAUDE_CODE_MAX_OUTPUT_TOKENS", "MAX_MCP_OUTPUT_TOKENS",
	"BASH_DEFAULT_TIMEOUT_MS", "BASH_MAX_TIMEOUT_MS", "BASH_MAX_OUTPUT_LENGTH",
	"CLAUDE_BASH_MAINTAIN_PROJECT_WORKING_DIR",
	"DISABLE_PROMPT_CACHING", "DISABLE_PROMPT_CACHING_HAIKU", "DISABLE_PROMPT_CACHING_SONNET",
	"DISABLE_PROMPT_CACHING_OPUS", "DISABLE_PROMPT_CACHING_FABLE",
}

// stripEnvPrefixes removes every variable whose name starts with one of them: Git's indexed
// configuration overrides.
var stripEnvPrefixes = []string{"GIT_CONFIG_KEY_", "GIT_CONFIG_VALUE_"}

// setEnv is set in the child: no background work keeps `-p` open, no auto-memory writes under
// the user's ~/.claude, no update ever swaps the executable.
var setEnv = []string{"CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1", "DISABLE_UPDATES=1"}

// childEnv is base minus the strip list, plus setEnv, CLAUDE_CONFIG_DIR=configDir, HOME when home
// is not empty and CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR=3 when a stored token is given (the
// strip list always applies first). The token itself travels on fd 3 (see tokenPipe), never in
// the env.
func childEnv(base []string, home, token, configDir string) []string {
	drop := map[string]bool{"HOME": home != ""}
	for _, k := range stripEnv {
		drop[k] = true
	}
	for _, kv := range setEnv {
		drop[kv[:strings.IndexByte(kv, '=')]] = true
	}
	out := make([]string, 0, len(base)+len(setEnv)+1)
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if !drop[k] && !hasStrippedPrefix(k) {
			out = append(out, kv)
		}
	}
	out = append(out, setEnv...)
	out = append(out, "CLAUDE_CONFIG_DIR="+configDir)
	if home != "" {
		out = append(out, "HOME="+home)
	}
	if token != "" {
		out = append(out, "CLAUDE_CODE_OAUTH_TOKEN_FILE_DESCRIPTOR=3")
	}
	return out
}

func hasStrippedPrefix(k string) bool {
	for _, p := range stripEnvPrefixes {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}

// roundArgs is the exact argv (without the binary) for round n. There is no positional prompt:
// -p reads the prompt from stdin, which has no size limit (see session.runRound). Everything is
// passed again on every round: -p --resume restores neither the permission mode, --settings nor
// --mcp-config. Never --bare, --dangerously-skip-permissions, bypassPermissions or --continue.
func roundArgs(sessionID string, n int, model, effort, settingsPath string) []string {
	args := []string{"-p"}
	if n == 1 {
		args = append(args, "--session-id", sessionID)
	} else {
		args = append(args, "--resume", sessionID)
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	if effort != "" {
		args = append(args, "--effort", effort)
	}
	args = append(args,
		"--output-format", "stream-json", "--verbose", "--include-hook-events",
		"--permission-mode", "acceptEdits", "--permission-prompts", "none",
		"--allowedTools", "Bash",
		"--settings", settingsPath, "--setting-sources", "",
		"--strict-mcp-config", "--mcp-config", `{"mcpServers":{}}`,
		"--no-chrome",
	)
	if n == 1 {
		args = append(args, "--append-system-prompt", component.Constraints)
	}
	return args
}

// roleRoundArgs is roundArgs for a role. Every role requests schema-constrained output
// (--json-schema) with the schema its phase handed over in the task (executor.Task.Schema) on
// every invocation, the first with --session-id (never --resume, --continue or --fork-session)
// and later feedback rounds of the same role session with --resume; Shape and Review frame the
// task with their own constraints.
func roleRoundArgs(role, schema, sessionID string, n int, model, effort, settingsPath string) []string {
	args := roundArgs(sessionID, n, model, effort, settingsPath)
	if role == "" || role == "build" {
		return append(args, "--disallowedTools", wakeupTool, "--json-schema", schema)
	}
	for i, a := range args {
		if a == "--append-system-prompt" && i+1 < len(args) {
			args[i+1] = constraintsFor(role)
		}
	}
	if role == "shape" {
		for i, a := range args {
			if a == "--allowedTools" && i+1 < len(args) {
				extra := []string{"--disallowedTools", "Edit,Write,MultiEdit,NotebookEdit," + wakeupTool}
				args = append(args[:i+2], append(extra, args[i+2:]...)...)
				break
			}
		}
	} else if role == "review" {
		args = append(args, "--disallowedTools", wakeupTool)
	}
	return append(args, "--json-schema", schema)
}

// shapeEnv is env with exactly one GIT_OPTIONAL_LOCKS=0, so Git does not refresh the index
// during a Shape session.
func shapeEnv(env []string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, "GIT_OPTIONAL_LOCKS=") {
			out = append(out, kv)
		}
	}
	return append(out, "GIT_OPTIONAL_LOCKS=0")
}
