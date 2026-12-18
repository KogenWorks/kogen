# Skip stage results for short invalid slugs

Slug: kogen-result-skip-short-invalid-slug
Model: not applicable — withResult only evaluates a stateless slug-validation predicate before writing a stage result file
Acceptance:
- .kogen/intents/kogen-result-skip-short-invalid-slug/acceptance.feature
- features/steps/kogen-result-skip-short-invalid-slug__steps.js

`withResult` in `cli/result.go` currently skips writing `.kogen/local/results/<slug>/<stage>.json` using `!slugRe.MatchString(inv.slug)`, which matches 1- and 2-character strings even though `validateSlug` in `cli/slug.go` requires a minimum length of 3 characters. Replace that check in `cli/result.go` with `validateSlug(inv.slug) != nil` so `withResult` skips writing any stage result directory or file when `inv.slug` fails `validateSlug` across `shape`, `approve`, and `build`. Invalid short slugs continue to exit 2 with the `intent/invalid_slug` refusal, and valid slugs of 3 or more characters continue to write `.kogen/local/results/<slug>/<stage>.json` unchanged. Add unit tests in `cli/result_test.go` verifying that 1- and 2-character invalid slugs write no result file. Do not touch any protected path. (evidence: cli/result.go; cli/slug.go; cli/main.go; cli/result_test.go)

## Decisions
- `withResult` in `cli/result.go` skips writing any stage result file when `inv.slug` fails `validateSlug` (including 1- and 2-character slugs such as `a` and `ab`), across `shape`, `approve`, and `build`. (evidence: cli/result.go; cli/slug.go) (source: request)
- Running `kogen intent approve ab --project <dir>`, `kogen intent build ab --project <dir>`, or `kogen intent shape ab <file> --project <dir>` still exits 2 with the `intent/invalid_slug` refusal and creates no `.kogen/local/results/ab` directory or result file. (evidence: cli/main.go; cli/slug.go) (source: request)
- Valid slugs of 3 or more characters continue to write `.kogen/local/results/<slug>/<stage>.json` unchanged. (evidence: cli/result.go; cli/result_test.go) (source: request)
- Unit tests in `cli/result_test.go` verify that 1- and 2-character invalid slugs write no result file. (evidence: cli/result_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. (source: request)

## Source comparison
- Addressed: The Problem reproduces `kogen intent approve ab --project $T/proj` on `f29b762e` printing `intent/invalid_slug: Invalid slug: minimum length is 3 characters. Suggestion: abx (not accepted automatically).` (exit 2) while creating `.kogen/local/results/ab/approve.json`. Wanted 1 and 2 are covered by the `ab` and `a` acceptance scenarios across `approve`, `build`, and `shape`, plus the invalid non-short slug check in the third scenario.
- Addressed: Wanted 3 is covered by the third acceptance scenario verifying `.kogen/local/results/<slug>/<stage>.json` for 3-character and longer valid slugs across `approve`, `build`, and `shape`, alongside existing tests in `cli/result_test.go`. (evidence: cli/result_test.go)
- Addressed: Wanted 4 is covered by the unit test requirement in `## Tests` for `cli/result_test.go`.
- Superseded: Only the `!slugRe.MatchString(inv.slug)` guard in `withResult` (`cli/result.go`) is replaced by `validateSlug(inv.slug) != nil`. All four owner decisions and Not wanted are carried in `## Decisions`. No requested outcome is omitted or conflicts with protected paths. (evidence: cli/result.go; cli/slug.go)

## Tests
- Skip stage result files in `withResult` when a slug fails `validateSlug`: add unit test cases in `cli/result_test.go` verifying that one- and two-character invalid slugs write no result file across `shape`, `approve`, and `build` (unit)
- Refuse short invalid slugs with exit 2 and create no result directory or file: exercise `approve`, `build`, and `shape` through the built CLI binary (scenario)
- Preserve stage result files for valid slugs of three or more characters: retain existing stage-result tests in `cli/result_test.go` and verify valid slugs through the built CLI binary (regression)

## Feasibility
- none
