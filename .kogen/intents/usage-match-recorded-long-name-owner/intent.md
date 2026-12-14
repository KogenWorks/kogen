# Match recorded long name owners in usage

Slug: usage-match-recorded-long-name-owner
Model: not applicable — the change resolves a name from existing identity files and holds no state worth modeling
Acceptance:
- .kogen/intents/usage-match-recorded-long-name-owner/acceptance.feature
- features/steps/usage-match-recorded-long-name-owner__steps.js

`kogen intent usage --slug <original>` with a valid original name longer than 48 characters currently selects nothing when the records are stored under the settled name, even though a published or local identity file maps the original spelling to that settled name. After this change the original and the settled spelling select identical records, totals and groups, in the same project, including published mappings, later collisions where an alternate settled name was recorded, same-prefix owners, and `--project` given from an unrelated directory. A name is selected by its original spelling only once its identity exists: with no identity file the original selects nothing, and adding the identity makes it select the settled name's records. Usage never creates, fabricates or changes any file, directory or index entry.

The edit has two implementation files. In `cli/usage.go`, `usageCommand` right after the `usageScan` value is built and before `s.scan(id, lineage)` reads `filters["slug"]` as a string; for a valid raw slug longer than `maxIntentSlug` it uses the existing ownership search on the discovered project root and replaces the filter with the settled name only when an owner exists. In `cli/slug.go`, `ownedSlug(project, raw string) (string, bool, error)` is extracted from the existing published-then-local identity scans of `resolveSlug`, returns `"", false, nil` when no owner exists, performs no reservation and no digest prediction, and is reused by `resolveSlug`, which keeps directory creation for reservations. Invalid, short, missing and unowned filters stay unchanged; diagnostic lookup, writing-command semantics and the four phases are unchanged. Nothing is retired and no comments, fallbacks or options are added.

## Decisions
- Usage settles a valid long slug filter to its recorded owner through the same candidate that adds the helper: `usageCommand` calls `ownedSlug(s.root, raw)` between building `usageScan` and `s.scan`, and sets `filters["slug"]` only when `err == nil && found`. (constraint: a helper without the usageCommand call fails the requirement) (constraint: invalid, short, missing and unowned filters are left unchanged) (evidence: cli/usage.go; cli/slug.go) (source: request)
- `ownedSlug` returns `"", false, nil` on absence, performs no reservation, directory creation or digest prediction, and `resolveSlug` reuses it before considering new candidates, keeping `MkdirAll` for reservations. (constraint: never fabricate an owner from a digest) (constraint: no file or index changes by usage) (evidence: cli/slug.go) (source: request)
- Original and settled names select identical records, totals and groups, including published mappings, later collisions, same-prefix owners and `--project` from an unrelated directory; a record owns exactly the full original name stored in it. (constraint: before the identity exists the original selects nothing; after it exists it selects the settled name's records) (evidence: cli/usage.go; cli/slug.go) (assumption: identity of selection is judged on records, totals and groups; the scope's filters legitimately show the settled name for a mapped original) (source: request)
- No change to diagnostic lookup, phase behavior or runtime permissions; acceptance is an offline JavaScript driver using the built CLI against disposable fixtures with `{timeout: -1}` on every new step and hook and no child deadlines. (decision: D4, round 1) (constraint: no comments, fallbacks, options or settings) (evidence: cli/slug.go; cli/usage.go; cli/usage_test.go) (source: request)
- usageCommand settles a valid long slug filter via ownedSlug between building usageScan and s.scan, setting filters["slug"] only when an owner exists (decision: D1, round 1) (constraint: invalid, short, missing and unowned filters unchanged) (evidence: cli/usage.go; cli/slug.go) (source: request)
- ownedSlug extracted from resolveSlug's published-then-local scans, returns "", false, nil on absence, no reservation or digest prediction; resolveSlug reuses it and keeps MkdirAll for reservations (decision: D2, round 1) (evidence: cli/slug.go) (source: request)
- Acceptance is an offline JavaScript driver with the built CLI, {timeout: -1}, no child deadlines (decision: D3, round 1) (evidence: cli/usage_test.go) (assumption: Scratch run of the feature passed 6 scenarios/68 steps with the correct overlay and each of the 6 wrong overlays failed its named scenarios; this session's commands are not Kogen records.) (source: request)

## Source comparison
- Addressed: usageCommand call site before `s.scan` and extracted `ownedSlug` shared with `resolveSlug` (request wanted items 1 and 2; controls.json correct implementation and wrong implementations without the call, with digest prediction and with writes).
- Addressed: identical records, totals and groups for published mappings, later collisions, same-prefix owners and `--project` from an unrelated directory (request item 3; acceptance.feature scenarios 1 and 2).
- Addressed: the synthetic project with only `.kogen/local/runs/123abcde/result.json` naming `kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265` and a completed Build provider_call with input 19, queried by the settled name (one request), the original `kogen-coordinator-reject-dangling-local-configuration-links` (zero), then after a local identity file is added (one request, 19 input tokens), with no file changes by usage (request item 4; scenario 3).
- Addressed: short, invalid and unowned filters unchanged (scenario 4); offline JavaScript fixtures, `{timeout: -1}`, helpers declared (request item 5).
- Omitted by request: phase changes, diagnostic lookup, runtime permission changes in product code, and the retired attempts fe4ad926, a42cb3cc, 1952d9da and correction 944125ad (history, not behavior).

## Tests
- A long original name selects the settled name's records identically for local, published and collision-displaced alternate identities, from an unrelated directory: scenario outline "The original and the settled spelling select identical records" through the built CLI (scenario)
- Same-prefix owners select only their own records: scenario "Owners of names with the same prefix and a later collision select only their own records" (scenario)
- The original selects nothing before its identity exists, selects one request with 19 input tokens after, and usage changes no file: scenario "A name is selected by its original spelling only once its identity exists and usage changes no file" (scenario)
- Short, invalid and unowned filters keep their meaning: scenario "Short, invalid and unowned filters keep their meaning" (scenario)
- Reservation, settling and usage behavior already covered remain: cli/slug_test.go, cli/usage_test.go and the existing resolveSlug callers (existing)

## Feasibility
- none
