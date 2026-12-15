# Normalize guided login lineup line endings

Slug: kogen-guided-login-normalize-crlf-models
Model: not applicable — this is a single text transformation with no state transitions.
Acceptance:
- .kogen/intents/kogen-guided-login-normalize-crlf-models/acceptance.feature
- features/steps/kogen-guided-login-normalize-crlf-models__steps.js
- features/steps/kogen-guided-login-normalize-crlf-models__driver/observe_test.go

`withBuildRole(text, baseURL string) (string, error)` in `cli/login_guided.go` takes the contents of `.kogen/models.yaml` and the Build base URL. Replace the mixed-CRLF/LF result with valid LF-only YAML when adding or replacing the `build:` block in a CRLF-delimited lineup. Return the updated text and no error for the supported inputs. Limit the production change to this rewrite. Do not change guided login, its confirmation or write behavior, the supported lineup layouts, or any protected path. (evidence: cli/login_guided.go; .kogen/project.yaml)

## Decisions
- Calling `withBuildRole` on a CRLF-delimited `.kogen/models.yaml` (both when adding `build:` and when replacing an existing `build:` block) returns valid YAML using LF (`\n`) line endings with no `\r` characters anywhere in the result. (source: request)
- Untouched roles (such as `shape` and `review`), comments, and indentation from a CRLF `.kogen/models.yaml` are preserved with LF line endings. (source: request)
- LF-delimited and UTF-8 BOM-prefixed `.kogen/models.yaml` inputs continue to work as before. The rewrite already omits the leading BOM in the result. (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- Preserve the existing Build role settings: `provider: openai-compatible`, `model: qwen4-max`, `effort: high`, and `base_url` set to the supplied URL. (evidence: cli/login_guided.go; cli/login_guided_test.go) (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. Decided by Almir in chat on 11 Dec 2026. (source: request)
- [all repositories] Reusable modules come before extracting a library: Reusable modules inside a codebase come before extracting a library. Decided by Almir in chat on 10 Dec 2026. (source: request)
- [all repositories] Commits carry his real identity and are signed by a plain git commit; no AI attribution: Every commit is authored as Almir Sarajcic (no diacritics), signed with his GitHub-enrolled GPG key, and shows Verified on GitHub. A plain git commit does the signing (commit.gpgsign set in every checkout on every host); no special flags, no amend, re-sign or rewrite workarounds. No AI or Claude attribution, ever. (source: request)
- [kogen] No hard limits on time, size or tries: No hard limits on time, size or tries anywhere in Kogen; only soft targets. Reason: a limit that suits a small repository blocks a large one. Decided by Almir in chat on 10 Dec 2026. (source: request)

## Source comparison
- Addressed: The Problem reports mixed line endings on `704aaf6`. “Reproduce the reported CRLF insertion” carries the exact CRLF bytes (including the final delimiter) and `https://example.com/v1` from that call. Wanted 1 and 2 are also covered for both operations by the two preservation scenarios, with byte-for-byte output and the real lineup loader for the schema-complete fixtures. The report's minimal input is valid YAML syntax but lacks role settings required by that loader; its result is compared to the exact expected YAML rather than held to a new schema requirement.
- Addressed: Wanted 3 is exercised in the same insertion and replacement scenarios with plain LF and UTF-8 BOM-prefixed inputs; the BOM also works in combination with CRLF. Existing LF and BOM tests remain. (evidence: cli/login_guided_test.go)
- Superseded: Only the mixed line endings in the returned CRLF rewrite are replaced; the Build fields and all other supported behavior stay. The four owner decisions and “Not wanted” are carried in Decisions, and the protected-file boundary is carried in Scope above. No requested outcome is omitted or conflicts with protection.

## Tests
- Add or replace Build in a CRLF lineup and return only LF: add focused regression cases in `cli/login_guided_test.go` for the reported input and an existing Build block; exercise both through the acceptance rewrite (regression)
- Preserve untouched roles, comments and indentation in loadable CRLF lineups: the two preservation scenarios compare the whole returned document and load it with `project.LoadModels(root string) (*project.ModelLineup, error)` (integration)
- Keep LF and UTF-8 BOM behavior: retain `TestWithBuildRoleKeepsTheOtherRoles` and `TestWithBuildRoleBOM` and exercise both rewrite operations with the LF and BOM inputs in acceptance (existing)

## Feasibility
- Go 1.27.2 and Node 24.21.0 are available. The two existing rewrite tests, including BOM insertion and replacement, ran and passed with the local Go module cache and no network (exit 0). The pinned coordinator loader requires model and effort fields beyond the YAML syntax of the minimal repro, and can load a schema-complete lineup from a temp project with only `.kogen/models.yaml`.
- The acceptance bridge uses the pinned Go toolchain and cached dependencies to run the submitted observer in `cli` via a Go test overlay. It calls the real `withBuildRole`, checks that every selected case ran and checks returned text; for schema-complete inputs it loads the result from a temporary `.kogen/models.yaml`. There is no login, provider transport, repository lineup edit or assertion about the Build's choice of test names. The JavaScript syntax, Go formatting and configured Cucumber binding dry run passed (exit 0).
- The correct overlay and seven isolated wrong overlays touch only unprotected `cli/login_guided.go`; each patch passed `git apply --check` against its intended scratch tree (exit 0). The final observer's good control passed using loadable LF and BOM+LF rewrites. Its bad control reached the carriage-return, byte and loader assertions independently of the unimplemented CRLF normalization (exit 1, intentional).
- evidence: {"id":"guided-models-crlf-observer","kind":"observer","inputs":["features/steps/kogen-guided-login-normalize-crlf-models__steps.js","features/steps/kogen-guided-login-normalize-crlf-models__driver/observe_test.go"],"observers":["features/steps/kogen-guided-login-normalize-crlf-models__steps.js","features/steps/kogen-guided-login-normalize-crlf-models__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-guided-login-normalize-crlf-models__steps.js good","exit":0,"output":"Accepted exact loadable LF rewrites\n"},{"name":"bad","command":"node features/steps/kogen-guided-login-normalize-crlf-models__steps.js bad","exit":1,"output":"Rejected carriage return, changed bytes and invalid YAML\n"}]}
