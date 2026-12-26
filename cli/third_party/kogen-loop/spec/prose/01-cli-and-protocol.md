# CLI and Process Protocol

### CLI-1: Command surface and usage refusals

`kogen-loop` exposes `--help` (`-h`, `help`), `version`, `capabilities --json`, and `run --task FILE|-`. Help prints a usage line to stdout with empty stderr and exits 0. `capabilities --json` works offline without credentials and reports `protocol: "kogen-loop/v1"`, `library: "loop/v1"`, non-empty `version`, the core providers (`chatgpt`, `supergrok`, `anthropic`, `openai-compatible`, `messages-compatible`), the core tools (`read_file`, `write_file`, `replace_text`, `list_files`, `search_text`, `shell`, `view_image`, `documentation`), `terminal_default: ["finish"]`, `session_resume: "transcript"`, `context_policies: ["condense_over_budget"]`, `usage: "provider"`, `images: true`, `subagents: false`, and `compaction: true`. `version` prints `"kogen-loop "` followed by the same version label reported by `capabilities --json` and exits 0. Missing or unknown subcommands, `capabilities` without `--json`, and extra arguments to `version` print usage to stderr with empty stdout and exit 2. `run` with a missing `--task`, a repeated `--task`, or extra positional arguments emits `error` (`loop/invalid_task`) and `session.ended` (`exit: 2`) and exits 2.

### CLI-2: Strict task decoding, validation, and capability refusals

`kogen-loop run --task FILE|-` decodes one strict JSON object and validates it before any provider request. It refuses a missing task file, empty input, a foreign `protocol` (`loop/unsupported_protocol`), duplicate JSON keys, wrong-case field names, unknown fields, trailing JSON data, an empty, nonexistent, or non-directory `root`, an empty `prompt`, a missing or unknown `role.provider`, a missing or blank `goal`, a negative or overflowing `deadline_seconds`, `session.resume: true` without `session.dir`, and any unsupported capability in `requires` (`loop/unsupported_capability`). Every refusal exits 2, emits `error` followed by `session.ended` (`status: "failed"`, `exit: 2`), and makes zero provider requests.

### CLI-3: Event stream invariants, timing, and secret safety

Every `kogen-loop run` writes only JSON Lines `api.Event` records to stdout with `protocol: "kogen-loop/v1"`, gapless `seq` starting at 1, and RFC 3339 UTC `time`. A completed run that checks a failing goal then succeeds after a tool call emits `session.started` (with `session_id`, `resumed`, and `capabilities_digest`), `request.started`, `request.attempt`, `response` (with integer `model_ms`), `tool.call`, `tool.result` (with integer `elapsed_ms`), `turn.timing` as the last event of each turn (carrying `wall_ms`, `provider_wait_ms`, `backoff_ms`, `tool_ms`, `tool_wall_ms`, and `overhead_ms`), `round.ended` (with `ending`, `requests`, and `usage`), and exactly one final `session.ended` (`status: "ended"`, `exit: 0`, and `timing` including `session_wall_ms`). `api.Event.MarshalJSON` refuses any field colliding with `protocol`, `seq`, `time`, or `type`. ChatGPT OAuth tokens and Anthropic API keys never appear in emitted events on completed runs or provider 4xx refusals that echo them.

### CLI-4: Transcript persistence, resume, and mismatch refusal

With `session.dir`, a completed round writes `session.json` with mode `0600` inside a `0700` directory. A subsequent `resume: true` run continues the conversation with `session.started` reporting `resumed: true` and the same `session_id`, sending the prior prompt and the new `prompt` as feedback. `resume: true` refuses a missing transcript, a `session.json` larger than 67108864 bytes, or a mismatch in role, instructions, or tool definitions with `loop/session_mismatch` and exit 2 before any provider request. A failed round exits 1 and leaves the previously written `session.json` bytes intact.

### CLI-5: Round deadline and signal interruption

A positive `deadline_seconds` bounds the whole round; expiry emits `error` (`loop/deadline`) and `session.ended` (`status: "failed"`, `exit: 1`) and exits 1. Sending `SIGINT` during an active shell call terminates its spawned process group, emits `session.ended` (`status: "interrupted"`, `exit: 130`), and exits 130.
