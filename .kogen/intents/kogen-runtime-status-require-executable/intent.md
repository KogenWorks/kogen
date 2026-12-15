# Require an executable Claude Code runtime

Slug: kogen-runtime-status-require-executable
Model: not applicable — the status line describes one filesystem snapshot; this change adds no state or transitions.
Acceptance:
- .kogen/intents/kogen-runtime-status-require-executable/acceptance.feature
- features/steps/kogen-runtime-status-require-executable__steps.js

In `runtimeStatus(home)`, replace the regular-file-only rule for `installed`. An executable regular file at the pinned path reports `claude-code runtime: Claude Code <version> installed (<path>)`, with the pinned version and full path. A missing path, a directory, or a regular file with no execute permission bits reports `claude-code runtime: Claude Code <version> not installed`, with the pinned version. At least one execute permission bit is sufficient for a regular file. Preserve the existing version and path selection; do not run the runtime to determine its status.

## Decisions
- The observable entry point is text-mode `kogen provider list`. It continues to report the status of the version and path selected by `claudecode.Active(home)` without launching Claude Code. (evidence: cli/native.go; cli/internal/claudecode/update.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. Existing active-versus-pin selection is unchanged; the status check adds no fallback. (evidence: cli/internal/claudecode/update.go) (source: request)
- No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Addressed: Wanted 1 and the 64103fd reproduction identify the false `installed` result for a pinned regular file with no execute bits. The 0644 scenario repeats the filesystem input with the reported pin, 2.1.318, at `.kogen/claude-code/2.1.318/claude` under the isolated home. It checks the same status line through the CLI rather than depending on the temporary Go test run by `go test -v . -run TestTmpRuntimeStatusNonExec` in `cli` in the historical reproduction.
- Addressed: Wanted 2 is preserved by both executable-file scenarios, including the exact version and full path in the `installed` line. Wanted 3 is preserved by the missing-path and directory scenarios, both checking the exact `not installed` line.
- Superseded: the regular-file-only status rule in `cli/native.go`, not the selection rule in `cli/internal/claudecode/update.go`. The Decisions preserve the three owner decisions and the request's exclusions; no requested behavior is omitted or conflicts.

## Tests
- Regular file without execute bits: extend `TestProviderListRuntimeLine` with the false-installed regression and require the exact not-installed line (regression)
- Executable regular file: preserve installed status coverage in `TestProviderListRuntimeLine`; acceptance checks both supplied executable modes (integration)
- Missing path or directory: retain `TestProviderListRuntimeLine` coverage for each uninstalled case (existing)

## Feasibility
- Go, Node and the configured Cucumber installation were present (probe 1: exit 0, 0.1 s).
- A scratch build and text-mode `provider list` under a temporary home reproduced the false-installed line for the non-executable pinned file on the current checkout (probe 2: exit 0, 12.0 s).
- Generated the candidate implementation controls as patches against `cli/native.go` (probe 3: exit 0, 0.3 s).
