# Report slug diagnostics in rune positions

Slug: kogen-validate-slug-rune-positions
Model: not applicable — validation depends only on the supplied slug
Acceptance:
- .kogen/intents/kogen-validate-slug-rune-positions/acceptance.feature
- features/steps/kogen-validate-slug-rune-positions__steps.js

In `validateSlug` (`cli/slug.go`), measure the minimum length of 3 in Unicode runes and report every diagnostic position as the 1-based rune position in the original input. A dash is trailing only when it is the last rune, and a double-dash diagnostic identifies the second dash of the adjacent pair. Replace byte-based counting and positions, without admitting any non-ASCII characters into valid slugs.

## Decisions
- All existing ASCII slug validation rules, error code `intent/invalid_slug`, and suggestion behavior remain unchanged. Preserve diagnostic order and the full refusal format, including exit 2 and the notice that the suggestion is not accepted automatically. (evidence: cli/slug.go; cli/slug_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. Slug settlement and command routing are unchanged. (evidence: cli/slug.go; cli/main.go) (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)
- Acceptance exercises the existing `kogen intent shape -- <slug> -` entry point with empty stdin in a temporary working directory. Slug validation runs before reading the request, so the valid boundary case reaches the existing empty-request refusal and no case needs provider access. The step checks the exit code, exact stdout line and empty stderr from the checkout-built CLI. (evidence: cli/main.go; cli/slug.go; cli/native.go; .kogen/project.yaml) (source: request)

## Source comparison
- Addressed: Wanted 1–3 map to the first three scenarios in `acceptance.feature`, which assert the requested diagnostics in order, together with the unchanged code and exact suggestions observed on the current CLI. The uppercase scenario also checks the request's general rule for positions after multibyte runes.
- Superseded: the byte length and byte positions described in the Problem and reproduced against the current checkout are replaced by the rune measurement in the outcome above. The old diagnostic values are reproduction evidence, not accepted results.
- Addressed: Wanted 4 maps to the preservation decision, the ASCII outline and adjacent valid boundary case in `acceptance.feature`, and the retained `TestSlugValidation` cases. The three owner decisions and the Not wanted exclusions are carried under Decisions. No requested behavior is omitted or conflicts with the contract; no protected production paths need edits.

## Tests
- Minimum length in runes: add the reported too-short UTF-8 case to `TestSlugValidation` (regression)
- Invalid-character and uppercase positions in runes: extend `TestSlugValidation` with the UTF-8 diagnostic cases (regression)
- Trailing and repeated dash positions in runes: add the reported dash cases to `TestSlugValidation` (regression)
- Unchanged ASCII validation and suggestion behavior: retain `TestSlugValidation` (existing)
- CLI refusal code, ordered diagnostics and unchanged suggestions: exercise the UTF-8 reproductions and ASCII cases through `acceptance.feature` (scenario)

## Feasibility
- Go 1.27.2 and Node 24.21.0 are available on the shaping host. `TestSlugValidation` passes on the unchanged tree. (probe 1: exit 0, 21.8 s)
- A checkout-built CLI reproduced all three reported byte-counting failures and confirmed that empty stdin distinguishes validation refusal from the valid slug reaching request reading. (probe 2: exit 0, 18.1 s)
- Generated the bounded implementation control overlays from the current `cli/slug.go` without changing the source checkout. (probe 3: exit 0, 0.1 s)
- The configured Cucumber runner, restricted to the ASCII outline, passed all six examples against the unchanged CLI, including passing a leading dash after `--`. (probe 4: exit 0, 25.9 s)
