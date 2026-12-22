# Run record

Kogen sends nothing anywhere: the record stays in the checkout and a collector reads the file. No setting, flag or environment variable makes Kogen send run data, usage or project content to a server.

## Location, modes and append-only rule

Each command that opens a run record writes one newline-delimited JSON file at:

```text
.kogen/local/records/<run-id>.ndjson
```

When a run stores auxiliary sidecar files, they live under `.kogen/local/records/<run-id>/`.

- Directories `.kogen/local/records` and `.kogen/local/records/<run-id>/` are created with mode `0700`.
- Files — both `<run-id>.ndjson` and any sidecar files inside `.kogen/local/records/<run-id>/` — are created with mode `0600`.
- The `.ndjson` file is strictly **append-only**: lines are opened with append semantics and never rewritten, edited or truncated. Each line is one compact JSON object terminated by `\n`.
- An I/O error writing the record never fails the Kogen command itself.

Each stage result in `.kogen/local/results/<slug>/<stage>.json` links to the record created during that command via its optional `run` field (equal to `build_id` for Build) and omits `run` when the command created no record (such as a refusal before any run).

## Schema version and line envelope

Every line begins with the six fixed envelope fields:

| Field | Type | Meaning |
| --- | --- | --- |
| `v` | integer | Schema version; currently `1`. |
| `run` | string | Run identifier (the `<run-id>` stem of the file name: `<UTC timestamp>-<8 lowercase hex>` or the 8-hex Build id). |
| `seq` | integer | Strictly increasing 1-based sequence number within the file. |
| `at` | string | UTC RFC 3339 timestamp with microsecond precision (`YYYY-MM-DDTHH:MM:SS.ffffffZ`). |
| `stage` | string | Stage name, or `""` for `run_start` and `run_end`. |
| `event` | string | Event name. |

This specification defines **schema version 1** (`v: 1`). Within a schema version, fields are only added (additive-only); existing field names and meanings do not change or get removed without incrementing `v`. Event-specific fields cannot overwrite envelope keys.

## Lifecycle events: `run_start` and `run_end`

Every record begins with `run_start` (`seq: 1`) and finishes with `run_end`. **A record without a `run_end` line represents an unfinished or killed run** (for example, a process still running, crashed or terminated with `SIGKILL` before cleanup).

### `run_start`

| Field | Type | Meaning |
| --- | --- | --- |
| `command` | string | Command that opened the record: one of `shape`, `refine`, `revise`, `approve`, `build`, `resume`, `recheck`, `init`. |
| `intent` | string | Intent slug, or `""` when not applicable (such as `init`). |
| `parent` | string | Parent run id when resumed, otherwise `""`. |
| `root` | string | Root run id of the lineage or checkout root path, otherwise `""`. |
| `kogen_version` | string | Trimmed output of `kogen version` for the running Kogen installation. |
| `lineup` | object | Map from role name to `{tool, tool_version, model, effort}` describing the configured lineup. |
| `head` | string | Git `HEAD` commit SHA at run start, or `""`. |
| `os` | string | Operating system (`GOOS`). |
| `arch` | string | CPU architecture (`GOARCH`). |

### `run_end`

`run_end` closes the record and folds summary totals over the standard events written during the run:

| Field | Type | Meaning |
| --- | --- | --- |
| `outcome` | string | Terminal outcome of the run. |
| `error_class` | string | Error class when the run ended with an error, otherwise `""`. |
| `failed_stage` | string | Stage that failed, otherwise `""`. |
| `first_error` | string | First line of the error (with the checkout root replaced by `.`, at most 240 runes), otherwise `""`. |
| `wall_ms` | integer | Elapsed wall time in milliseconds from `run_start` to `run_end`. |
| `usage` | object | Map from role name to `{input, cached, write, output, reasoning, unknown_requests}` folded from `model_turn` events. |
| `tool_calls` | object | Map from role name to a map from tool name to `{count, refused, failed, elapsed_ms}` folded from `tool_use` events. |
| `checks` | object | Map from check name to the latest `{command, wall_ms, exit, source}` from `check_run` events. |
| `rounds` | integer | Number of `round` events recorded during the run. |
| `waits` | object | Map from wait kind to `{count, wall_ms}` folded from `wait` events. |

## Standard events

The closed list of standard events is `model_turn`, `tool_use`, `check_run`, `round`, `wait` and `allowance` (alongside lifecycle events `run_start` and `run_end`).

### `model_turn`

Records one model turn and its reported token usage.

| Field | Type | Meaning |
| --- | --- | --- |
| `role` | string | Non-empty role name (for example `shape`, `build`, `review`). |
| `round` | integer | Non-negative round index. |
| `model` | string | Non-empty model identifier. |
| `effort` | string | Configured effort string (may be `""`). |
| `wall_ms` | integer | Non-negative turn duration in milliseconds. |
| `usage` | object | Non-empty map whose keys are drawn from `input`, `cached`, `write`, `output` and `reasoning`; each value is a non-negative integer or `null` when unknown (a `null` value increments `unknown_requests` in `run_end.usage`). |

### `tool_use`

Records one tool invocation.

| Field | Type | Meaning |
| --- | --- | --- |
| `role` | string | Non-empty role name. |
| `round` | integer | Non-negative round index. |
| `name` | string | Non-empty tool name. |
| `elapsed_ms` | integer | Non-negative tool duration in milliseconds. |
| `status` | string | One of `ok`, `refused`, `failed`. |

### `check_run`

Records one verification or readiness check execution.

| Field | Type | Meaning |
| --- | --- | --- |
| `name` | string | Non-empty check name. |
| `command` | string | Command string executed (or `""`). |
| `wall_ms` | integer | Non-negative check duration in milliseconds. |
| `exit` | integer | Exit status code. |
| `source` | string | One of `run`, `reused`, `skipped`. |

### `round`

Records one completed round.

| Field | Type | Meaning |
| --- | --- | --- |
| `n` | integer | Non-negative round number. |
| `wall_ms` | integer | Non-negative round duration in milliseconds. |
| `gates` | value | Required gate results for the round. |
| `feedback` | value | Required feedback summary for the round. |
| `checks_ms` | integer | Optional milliseconds spent running checks in the round. |
| `model_ms` | integer | Optional milliseconds spent waiting on model turns in the round. |

### `wait`

Records a wait interval during the run.

| Field | Type | Meaning |
| --- | --- | --- |
| `kind` | string | One of `lock`, `limit`, `backoff`, `person`, `parked`. |
| `wall_ms` | integer | Non-negative wait duration in milliseconds. |

### `allowance`

Records an allowance measurement.

| Field | Type | Meaning |
| --- | --- | --- |
| `name` | string | Non-empty allowance name. |
| `fraction` | number or `null` | Finite numeric fraction, or `null` when unavailable. |

## Long-value rule

Any string value in an event (at the top level or inside nested objects) longer than **4096 bytes** is never stored inline. Instead, the writer omits `<key>` and records:

- `<key>_sha256`: lowercase hex SHA-256 of the string's UTF-8 bytes
- `<key>_bytes`: byte length of the string

## Never recorded

The run record never stores:

- **Secrets or credentials** (tokens, API keys, cookies, credential files or private environment values).
- **Prompt text**, except as a checkout-relative file path pointing to a private `0600` sidecar file inside `.kogen/local/records/<run-id>/`.
