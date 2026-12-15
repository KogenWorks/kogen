# Fix guided login for BOM-prefixed lineups

Slug: kogen-guided-login-models-utf8-bom
Model: not applicable — this is a text transformation with no lifecycle or interacting state rules.
Acceptance:
- .kogen/intents/kogen-guided-login-models-utf8-bom/acceptance.feature
- features/steps/kogen-guided-login-models-utf8-bom__steps.js
- features/steps/kogen-guided-login-models-utf8-bom__driver/observe_test.go

`withBuildRole(text, baseURL string) (string, error)` in `cli/login_guided.go` must accept a valid `.kogen/models.yaml` beginning with a UTF-8 BOM (`\uFEFF`). Strip the leading BOM before parsing the `models:` block. Return the lineup with the QwenCloud `build:` role inserted when absent or replaced when present, preserving the other roles. The returned text has no leading BOM and loads without error via `project.LoadConfig(root string) (*project.Config, error)` when written as that project's `.kogen/models.yaml`. Keep unsupported layouts rejected with `errUnsupportedLineup`. The change is limited to the rewrite and its regression coverage in `cli/login_guided_test.go`; the existing login, confirmation, and write behavior remain unchanged. No protected files or repository lineup are changed.

## Decisions
- Normalize the leading UTF-8 BOM before parsing the block, not by accepting an unsupported layout or writing the BOM back. Do not emit a stray `\uFEFF` before `models:`. (evidence: cli/login_guided.go) (source: request)
- Preserve the existing Build role settings: `provider: openai-compatible`, `model: qwen4-max`, `effort: high`, and `base_url` set to the supplied URL. Keep the other roles intact. (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- Continue to return `errUnsupportedLineup` for inline `models: {...}` and non-empty files without `models:`. Keep existing non-BOM behavior. (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. A commit that shows Unverified or a test identity is removed from main at once. Refines dec-never-disable-commit-signing-20261008. Recorded from conversations of 14 Nov to 3 Dec 2026. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Addressed: Wanted 1 and 2, and the valid input from the Problem (`\uFEFFmodels:\n  shape:...`), are covered by Replace an existing Build role and Insert a missing Build role. Both run the real rewrite after `project.LoadConfig(dir)` accepts the input; they compare the output with the specified BOM-free lineup and load it with the same project loader. The URL and role fields are grounded in `cli/login_guided.go` and `cli/login_guided_test.go`.
- Addressed: Wanted 3 maps to the inline mapping and missing models scenarios, which verify the sentinel after BOM normalization. The Decisions preserve rejection for non-BOM input too. Wanted 4 maps to both native regression cases in Tests. Not wanted, the owner decisions, and the protection contract are carried in Decisions and the scope above.
- Superseded: the false `is not a models: block of roles; update the build role by hand` rejection of otherwise valid BOM-prefixed lineups, reported on `main` (`88d39f61`) with `go test -v -run TestReproWithBuildRoleBOM .` in `cli/`. Genuine unsupported layouts keep the sentinel; no login route or existing tests are retired.

## Tests
- Replace an existing Build role in a valid BOM-prefixed lineup without changing other roles: add a `withBuildRole` regression case in `cli/login_guided_test.go` (regression)
- Insert a missing Build role in a valid BOM-prefixed lineup without changing other roles: add a `withBuildRole` regression case in `cli/login_guided_test.go` (regression)
- Both returned lineups are BOM-free and load through `project.LoadConfig`: Replace an existing Build role and Insert a missing Build role in `acceptance.feature` (integration)
- Inline `models:` mappings and non-empty files without `models:` remain unsupported: the two refusal scenarios in `acceptance.feature` (scenario)

## Feasibility
- Go 1.27.2 ran the existing `TestWithBuildRoleKeepsTheOtherRoles` in `cli/` with a named run and pass in `go test -json` (exit 0, 32.2 s). The pinned coordinator sources confirm the `project.LoadConfig` and `ModelsPath` interfaces and the requirement for an initialized project (both inspection probes exit 0).
- Shape's acceptance helper runs the real rewrite in the CLI package without login or network access. The Go observer name `TestAcceptanceGuidedModelsBOM`, virtual overlay filename `acceptance_guided_models_bom_test.go`, and fixture transport key `KOGEN_ACCEPTANCE_GUIDED_BOM` belong only to the submitted test harness. The name filter confirms the observer ran; the scenarios assert the returned text and error and the loader result, not these names or the Build's choice of unit-test names. No product option or new product file is required.
- The final JavaScript passed `node --check` and the Go helper was formatted. The good control ran a real successful rewrite on a BOM-free fixture and a real inline rejection (exit 0, 31.0 s). The bad control reached independent byte, loader and sentinel assertions and detected each intended mismatch (exit 1, 27.7 s). Neither control depends on the missing production fix.
- The correct overlay and seven isolated wrong overlays touch only unprotected `cli/login_guided.go` and passed `git apply --check` against their intended trees (exit 0, 0.1 s).
- evidence: {"id":"guided-models-bom-observer","kind":"observer","inputs":["features/steps/kogen-guided-login-models-utf8-bom__steps.js","features/steps/kogen-guided-login-models-utf8-bom__driver/observe_test.go"],"observers":["features/steps/kogen-guided-login-models-utf8-bom__steps.js","features/steps/kogen-guided-login-models-utf8-bom__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-guided-login-models-utf8-bom__steps.js good","exit":0,"output":"Valid rewrite loaded and inline mapping refused\n"},{"name":"bad","command":"node features/steps/kogen-guided-login-models-utf8-bom__steps.js bad","exit":1,"output":"Wrong bytes, invalid YAML lineup and unexpected success rejected\n"}]}
