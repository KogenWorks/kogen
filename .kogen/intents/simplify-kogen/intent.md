# Remove unused Claude Code download overrides

Slug: simplify-kogen
Model: not applicable — this deletes unreachable override paths without changing the existing install or update states.
Acceptance:
- .kogen/intents/simplify-kogen/acceptance.feature
- features/steps/simplify-kogen__steps.js

Remove `setDownloadRetryDelayForTest`, `setDownloadIdleTimeoutForTest`, `setDownloadHeaderTimeoutForTest`, and `setSyncForTest` from `cli/internal/claudecode/runtime.go` and their adapter fields `downloadIdle`, `downloadHeader`, `downloadRetryDelay`, and `sync` from `cli/internal/claudecode/claudecode.go`. Remove the associated zero-value selections in `doBounded`, the install retry pause, and the download idle reader. Retain the existing constants as the direct inputs. Remove the dispatch in `syncFile` so the flush uses `f.Sync()` unconditionally, with its error still handled as before.

Limit production changes to the two named files. Do not add code comments, replacement knobs, compatibility aliases, or defensive paths. Leave other comments, seams, download checks, and error handling alone. Existing tests and configured checks remain in force; no test uses the retired setters or fields, so no test needs retirement. Acceptance checks the checkout's source without Git history, private knowledge files, job snapshots, or another Intent's bindings. No new runtime or external asset is delivered.

## Decisions
- Remove only the four unwritten adapter overrides and their branches; use `downloadHeaderTimeout` and `downloadIdleTimeout` (30 seconds each) and `downloadRetryDelay` (100 milliseconds) directly. Retain `downloadAttempts` (3) and the existing per-attempt multiplication. (evidence: cli/internal/claudecode/runtime.go; cli/internal/claudecode/claudecode.go) (source: request)
- No behaviour a test of real use covers changes. Preserve runtime size and SHA-256 verification before execution, and preserve native file and directory flushes and their existing error handling. (evidence: cli/internal/claudecode/runtime.go) (source: request)
- Treat the released builder's 16 KB note as an editing constraint, not a requirement to split or shrink either file to 16 KB. Use bounded source ranges and localized edits; no tool limit change is needed. (evidence: cli/third_party/kogen-loop/tools/tools.go) (source: request)
- Keep the repository's configured format, compile, test, no-home-paths, and suite checks as required delivery checks. (evidence: .kogen/project.yaml; test/suite.sh) (source: request)

## Source comparison
- Addressed: request item 1 names four setters, four fields, three zero-value fallbacks, and sync dispatch. The scope above removes those exact paths; the three acceptance scenarios check the absence of that surface and the retained fixed timing and native sync. Unrelated uses of the `sync` package and the retry-delay constant of the same name as the removed field stay.
- Addressed: the request's proof of no consumers matches checkout search: the setters occur only at their definitions, with no field initialization or writes outside them. The 30-second bounds, 100-millisecond base delay, 3 attempts, and `f.Sync()` in Decisions preserve the paths that currently run. No new behavior or comments are introduced, and configured checks and real-use tests stay unchanged.
- The request's approximate line count and 24 KB/30 KB file sizes describe the starting point, not delivery thresholds. The 16 KB note is addressed by bounded editing. No scope is superseded or omitted.

## Tests
- Remove the four setters and backing fields: The adapter no longer holds or exposes the unused overrides (scenario)
- Retain the fixed timeout and retry policy without zero-value fallback: Downloads use the existing fixed timing policy (scenario)
- Preserve native syncing without dispatch: Installation still syncs files without an override (scenario)
- Preserve existing runtime behavior: configured repository checks, including the Go package tests and the installed Claude Code Build scenarios in `spec/features/04-building.feature` (existing)

## Feasibility
- Node and Go are available; the two files are 24,511 and 30,410 bytes. (probe 1: exit 0, 0.1 s)
- The unchanged `go test -count=1 ./internal/claudecode` passes from `cli`. (probe 2: exit 0, 21.4 s)
- The correct source overlay applies to the checkout; each wrong overlay independently applies on top of it. (probe 3: exit 0, 0.2 s)
