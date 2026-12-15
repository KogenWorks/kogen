# Skip unusable entries in local slug scans

Slug: kogen-owned-slug-skip-local-subdirs
Model: not applicable — the change filters entries in one filesystem scan; it adds no lifecycle state or transition.
Acceptance:
- .kogen/intents/kogen-owned-slug-skip-local-subdirs/acceptance.feature
- features/steps/kogen-owned-slug-skip-local-subdirs__steps.js
- features/steps/kogen-owned-slug-skip-local-subdirs__driver/main.go

For a valid raw slug longer than 48 characters, `lookupSlug(project, raw)` and `settleSlug(project, raw)` return the resolved identity and a nil error when an unrelated subdirectory is present in `.kogen/local/slug-identities/`. Lookup stays read-only; fresh settlement writes the full raw slug to the local file named by the settled identity. A matching regular file still returns its existing identity. `ownedSlug(project, raw)` continues scanning after an entry listed in that directory disappears before it is read (`os.IsNotExist`); a later match returns its filename, `true`, and nil. Replace the local scan's errors for those two cases only. Leave published ownership, candidate collision and reservation rules, and other filesystem errors unchanged.

## Decisions
- Apply the requested skip behavior to local ownership scanning in `ownedSlug`; retain matching ownership and propagate other filesystem errors as before (evidence: cli/slug.go; cli/slug_lookup_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Addressed: the Request's 64103fd reproducer and Wanted 1 map to the two subdirectory scenarios in `acceptance.feature`. They retain the exact slug and `extra-dir` input, require the same identity as a clean checkout, and distinguish a successful read-only lookup from a successful reservation in `.kogen/local/slug-identities/`.
- Addressed: Wanted 2's `os.IsNotExist` between listing and reading maps to the disappearance scenario; it requires discovery of a later owner, not simply absence of an error. Wanted 3 maps to the matching regular-file scenario, which requires the recorded identity rather than a newly generated one.
- Superseded: the local ownership loop's directory-read and disappeared-entry errors (Request problem; `cli/slug.go`) are replaced only for the specified conditions. The published loop at `features/steps/.kogen-slug-identities/` remains unchanged. No requested behavior or settled decision is omitted or conflicts with the contract; the Not wanted exclusions are carried in Decisions.

## Tests
- Skip a local subdirectory and resolve without reserving: Lookup skips a local subdirectory without reserving (regression)
- Skip a local subdirectory and reserve the raw slug: Settlement skips a local subdirectory and reserves (regression)
- Keep an existing matching regular local identity: A matching regular file still owns the slug (integration)
- Continue to a later owner when an entry disappears between listing and reading: An entry disappears before it can be read (regression)
- Keep unrelated listing errors visible: `TestPreflightSlugLookupReadError` (existing)

## Feasibility
- The focused `TestReadOnlySlugLookup` passed on the unchanged checkout using the local Go 1.27.2 toolchain with module network access disabled (exit 0). The no-owner probe resolved the reproducer slug successfully; the fresh-identity scenarios obtain that reference from a clean checkout at runtime.
- The disappearance scenario uses a FIFO in the isolated temp directory: its writer removes the earlier regular owner only after the resolver starts reading the FIFO, which follows directory listing and precedes reading the victim. The focused Cucumber run passed this case with the proposed correct overlay (exit 0); no timing sleeps or network services are involved. The driver requires POSIX FIFO support (Linux and macOS); Shape exercised Linux.
- evidence: {"id":"local-slug-observer","kind":"observer","inputs":["features/steps/kogen-owned-slug-skip-local-subdirs__steps.js","features/steps/kogen-owned-slug-skip-local-subdirs__driver/main.go"],"observers":["features/steps/kogen-owned-slug-skip-local-subdirs__steps.js","features/steps/kogen-owned-slug-skip-local-subdirs__driver/main.go"],"checks":[{"name":"good","command":"node features/steps/kogen-owned-slug-skip-local-subdirs__steps.js good","exit":0,"output":"lookup: good observation accepted\nreservation: good observation accepted\nremoval: good observation accepted\n"},{"name":"bad","command":"node features/steps/kogen-owned-slug-skip-local-subdirs__steps.js bad","exit":1,"output":"lookup: bad observation rejected\nreservation: bad observation rejected\nremoval: bad observation rejected\n"}]}
