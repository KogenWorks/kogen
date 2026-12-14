# Resolve dangling links from their real parent

Slug: kogen-hook-dangling-link-real-parent
Model: not applicable — this is a path result for a fixed filesystem fixture, not a lifecycle or state transition.
Acceptance:
- .kogen/intents/kogen-hook-dangling-link-real-parent/acceptance.feature
- features/steps/kogen-hook-dangling-link-real-parent__steps.js
- features/steps/kogen-hook-dangling-link-real-parent__driver/observe_test.go

Correct `resolveReal(p string) string` in `cli/internal/claudecode/hook.go`: when the final symlink is dangling and its target is relative, replace resolution against the unresolved parent spelling with resolution relative to the real parent directory. Return the canonical target even though it does not exist. Keep the existing signature and behavior outside this case. This is path resolution, not a change to hook allow/deny policy.

## Decisions
- Resolve a relative dangling link against its real parent when any component of the parent path is a symlink. Return the canonical missing target whether it is outside or inside a protected directory. (source: request)
- Preserve resolution of absolute symlink targets and non-dangling symlinks, and preserve the missing suffix for missing paths under real directories. (evidence: cli/internal/claudecode/hook.go) (source: request)
- Shape supplies `TestAcceptanceResolveRealPath` and its private test inputs `KOGEN_ACCEPTANCE_RESOLVE_REAL_INPUT` and `KOGEN_ACCEPTANCE_RESOLVE_REAL_WANT`. These carry the fixture input and expected absolute path to the same-package observer. Its `resolveReal path mismatch: got ` diagnostic only distinguishes path inequality from fixture or runner failures. None of these test-only choices is a production interface or an assertion on product names or messages. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files: No AGENTS.md or GEMINI.md files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)

## Source comparison
- Addressed: Wanted 1 and 2, including the input and target geometry in the reported `go test -v -run ^TestReproResolveRealDanglingInSymlinkDir$ ./internal/claudecode` reproduction from `cli/`, appear in the first two scenarios. The outside case is the supplied reproduction; the inside case checks the protected-directory variant. The acceptance-owned observer calls the actual resolver, independent of the name of the Build's regression test.
- Addressed: Wanted 3 maps to the three preservation scenarios. The request's Not wanted and owner decisions are carried in Decisions; protection enforcement, dependency changes and unrelated cleanup are not part of this fix.
- Superseded: the unresolved-parent path join identified in the Problem is replaced by the real-parent outcome. No other resolver behavior or route is retired.

## Tests
- Relative dangling links under a symlinked parent resolve from the real parent, inside and outside the protected directory: add a native Go filesystem regression in the `cli/internal/claudecode` package (regression)
- Absolute dangling link targets retain their absolute base: Preserve an absolute dangling link target in `acceptance.feature` (integration)
- Non-dangling symlinks still resolve to their existing target: Preserve resolution of a non-dangling symlink in `acceptance.feature` (integration)
- Missing paths under real directories retain the full missing suffix: Preserve a missing path under a real directory in `acceptance.feature` (integration)

## Feasibility
- Go 1.27.2 ran the existing `cli/internal/claudecode` package tests on the unchanged tree (exit 0). The configured Cucumber runner invokes a named, acceptance-owned test through a Go overlay with offline module resolution. The final observer saw real passing named-test events on the unchanged tree (25.2 s); it rejected altered expected paths in each case with actual named-test mismatches (22.1 s). The two observer checks use direct real parents for the affected relative cases so neither assertion depends on the missing fix.
- The scoped implementation and five mutation patches passed `git apply --check` against their intended trees. Only the local, unprotected `cli/internal/claudecode/hook.go` is needed for the behavior change; the delegated executor hook and the protected dependencies and configuration remain unchanged.
- The Go observer was formatted and the JavaScript binding passed `node --check` (exit 0).
- evidence: {"id":"resolve-real-path-observer","kind":"observer","inputs":["features/steps/kogen-hook-dangling-link-real-parent__steps.js","features/steps/kogen-hook-dangling-link-real-parent__driver/observe_test.go"],"observers":["features/steps/kogen-hook-dangling-link-real-parent__steps.js","features/steps/kogen-hook-dangling-link-real-parent__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-hook-dangling-link-real-parent__steps.js good","exit":0,"output":"outside: path accepted\ninside: path accepted\nabsolute: path accepted\nnon-dangling: path accepted\nmissing: path accepted\n"},{"name":"bad","command":"node features/steps/kogen-hook-dangling-link-real-parent__steps.js bad","exit":1,"output":"outside: wrong path rejected\ninside: wrong path rejected\nabsolute: wrong path rejected\nnon-dangling: wrong path rejected\nmissing: wrong path rejected\n"}]}
