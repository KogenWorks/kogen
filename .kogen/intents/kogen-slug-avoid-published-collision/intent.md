# Avoid published slug collisions

Slug: kogen-slug-avoid-published-collision
Model: not applicable — this fixes candidate selection against existing records, without changing the slug lifecycle.
Acceptance:
- .kogen/intents/kogen-slug-avoid-published-collision/acceptance.feature
- features/steps/kogen-slug-avoid-published-collision__steps.js
- features/steps/kogen-slug-avoid-published-collision__driver/main.go

Fix `resolveSlug` in `cli/slug.go`: shortening a long raw intent slug must not return a candidate already published for another raw slug, even in a checkout with no local reservation. Preserve published identities for the same raw slug. Add the regression for both callers in `cli/slug_test.go`. No comments, no fallbacks, no options, nothing beyond these outcomes.

## Decisions
- `settleSlug(project, raw)` and `lookupSlug(project, raw)` each return `(string, error)`. For a long raw slug, a file in `features/steps/.kogen-slug-identities/<slug>` containing a different owner occupies that candidate. Skip it and return the next free candidate with a nil error, still honoring the existing local collision checks. The search ends at an eligible identity or an existing error outcome, not at a new attempt limit. (evidence: cli/slug.go) (source: request)
- If the published file contains the same raw slug, return its published identity with a nil error for both callers. Preserve short input handling, existing identity reuse, and the distinction between reserving on settlement and read-only lookup. (evidence: cli/slug.go; cli/slug_lookup_test.go) (source: request)
- Reusable modules inside a codebase come before extracting a library. No library extraction is needed. (source: request)
- No AGENTS.md or GEMINI.md files. (source: request)
- No hard limits on time, size or tries anywhere in Kogen; only soft targets. This fix introduces no limit and does not change the existing settled slug format. The repeated-collision scenario rejects a two-attempt cap; ruling out arbitrary time, size or attempt caps needs human evaluation of the change because a finite run cannot establish their absence. (evidence: cli/slug.go) (source: request)

## Source comparison
- Addressed: Wanted 1 and 2 are the first two Decisions and the four scenarios in `acceptance.feature`. Each caller is invoked on a separate temporary project containing only its stated published owner records. Foreign ownership must return the exact second candidate, while matching ownership must return the first. The repeated-collision scenario requires settlement to continue past two occupied candidates. The acceptance driver calls the real functions without depending on tests to be written in Build.
- Addressed: Wanted 3 is the regression in Tests, with `cli/slug_test.go` as its required destination. Existing local occupancy and identity reuse remain covered by the current Go tests.
- Superseded: the Request's report from `a8ce29d` (`go test -v -run TestReproPublishedSlugCollision .` from `cli/`) describes returning the foreign-owned candidate without error. The feature records the reported candidate and exercises the same published-only collision with a known raw slug because the full historical raw input was not supplied. The old result is rejected for both callers; no supported path is retired.
- Addressed: the Request's three owner decisions and its exclusions are retained above. The implementation and unit test changes need no protected path edits; the acceptance helper and control overlays are proof artifacts, not implementation deliverables.

## Tests
- Foreign published ownership blocks both settlement and lookup without a local reservation: add cases in `cli/slug_test.go` that independently call each function in a fresh temporary project and assert the next free candidate and nil error (regression)
- Repeated foreign published occupancy does not stop the search at the second attempt: exercise settlement with both initial candidates occupied (integration)
- Matching published ownership is reused by both callers: the two same-owner acceptance cases exercise the published map through each real function (integration)

## Feasibility
- Go 1.27.2 and the configured Node/Cucumber tools are available. The step builds the temporary driver from `cli/slug.go` and the owned Go helper using a Go overlay without changing the checkout. The correct control patch applied in scratch, the wrong patches applied against it in patch checks, and existing slug occupancy and reuse tests passed with the correct control applied.
- evidence: {"id":"published-slug-observer","kind":"observer","inputs":["features/steps/kogen-slug-avoid-published-collision__steps.js","features/steps/kogen-slug-avoid-published-collision__driver/main.go"],"observers":["features/steps/kogen-slug-avoid-published-collision__steps.js","features/steps/kogen-slug-avoid-published-collision__driver/main.go"],"checks":[{"name":"good","command":"node features/steps/kogen-slug-avoid-published-collision__steps.js good","exit":0,"output":"settleSlug: expected slug observed\nlookupSlug: expected slug observed\n"},{"name":"bad","command":"node features/steps/kogen-slug-avoid-published-collision__steps.js bad","exit":1,"output":"settleSlug: wrong slug rejected\nlookupSlug: wrong slug rejected\n"}]}
