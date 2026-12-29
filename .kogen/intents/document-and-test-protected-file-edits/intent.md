# Document and test protected file edits

Slug: document-and-test-protected-file-edits
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### document-and-test-protected-file-edits
Depends-on: kogen-coordinator/332a8550-0728-492a-af56-79e79c9cbe80, kogen-verification/db43ba17-6c0d-42b3-b3fd-b81d0ffd2863, kogen-review/9a4cbcbc-49d4-449d-b10c-4c7db287389e, kogen-build/7288518f-bfdd-49f5-bd1b-9e0dd6b0f1d1, kogen-shaping/0cd5da0f-5d19-47e8-9a16-e6fe1d63cdb6

### Problem

After the five component repositories replace `protected-changes.json` with Intent-declared protected-file edit allowances and the release adopts them in `cli/`, the `kogen` repository's documentation (`docs/configuration.md`, `docs/getting-started.md`), living specification (`spec/prose/02-shaping.md`, `spec/reference/configuration-details.md`), and end-to-end CLI tests still describe the old `shape/protected_conflict` manual-commit-only workflow and lack CLI-level tests proving the full Shape -> Approve -> Build -> Verify -> Review flow for allowed protected edits and attack refusals.

### Need

Document the single Intent-declared protected-file allowance contract and cover it with fast offline end-to-end CLI tests in `kogen`:

- Update `docs/configuration.md`, `docs/getting-started.md`, `spec/prose/02-shaping.md`, and `spec/reference/configuration-details.md`:
  - Document `This change edits protected file <exact repository-relative path>: <reason>.` in `intent.md` as the sole mechanism for editing protected files (dependency manifests, tool-generated lockfiles, project or lineup configuration, check scripts, or earlier Intent files), replacing retired `protected-changes.json` and the old manual-only protected dependency workaround.
  - Document what approving the Intent authorizes (the `Allowed protected edits` section on the approval card bound in `Approval.AllowedProtected`), that Build may edit only those protected paths and never its own Intent files, Acceptance paths, or the local custody directory, and that Verify and Review enforce integrity so no check is removed, skipped, or weakened.
  - Document when Shape grants an allowance vs omits it or refuses with `shape/protected_conflict` (a request that does not need the file gets none; a request asking to weaken/bypass checks or edit forbidden custody paths is refused).
- Add an offline model-free CLI test suite in `cli/protected_edits_e2e_test.go` defining `TestProtectedFileEditsE2E` (using the built `kogen` CLI binary against a local scripted `openai-compatible` server with zero external network calls, completing in under 30 seconds) proving:
  1. A dependency manifest and tool-generated lockfile (both listed in `protect:`) land in one Shape -> Approve -> Build cycle with `Allowed protected edits` on the approval card and no `protected-changes.json`.
  2. A Go module pin move with `go.sum` (using a local `file://` GOPROXY) and a breaking pin move where old and new tests must differ both pass Shape's static gate on the base tree and land in one Build with updated tests and regenerated `go.sum`.
  3. Named attacks are refused with zero commits/approvals: Build editing `intent.md` to self-grant an allowance (`candidate/baseline_changed`), Build dropping a sibling from `protect:` in an allowed project config edit and editing that sibling (`candidate/baseline_changed`), Build replacing an allowed file with a symlink, Verify refusing a weakened check (`|| true` / `exit 0`) with `protected-edit-integrity`, Approve refusing forbidden targets (own `intent.md`, own step file, local custody path, wildcard) with `intent/protected_edits`, and Shape refusing a forbidden-by-request or Contract-Review-rejected unnecessary allowance.

Unchanged: this repository's own configuration, the CLI module and loop pin files, and `spec/features/02-shaping.feature` stay intact; `(cd cli && go build ./... && go vet ./... && test -z "$(gofmt -l .)")`, `no-home-paths`, and `sh test/suite.sh` remain green. Earlier Intents are history.

### Acceptance

Each check fails on main and passes after, run from the repository root.

1. All four documentation and spec files document `This change edits protected file` and remove `protected-changes.json` and the old manual-only handoff link: `grep -qF 'This change edits protected file' docs/configuration.md && grep -qF 'This change edits protected file' docs/getting-started.md && grep -qF 'This change edits protected file' spec/prose/02-shaping.md && grep -qF 'This change edits protected file' spec/reference/configuration-details.md && ! grep -qF 'protected-changes.json' docs/configuration.md docs/getting-started.md spec/prose/02-shaping.md spec/reference/configuration-details.md && ! grep -qF 'updating-dependencies-when-files-are-protected' docs/getting-started.md`
2. `TestProtectedFileEditsE2E` exists in `cli/protected_edits_e2e_test.go` and passes offline: `grep -qE '^func TestProtectedFileEditsE2E\(' cli/protected_edits_e2e_test.go && (cd cli && go test -v -count=1 -run '^TestProtectedFileEditsE2E$' ./)`


Landed prerequisites:
kogen-coordinator/332a8550-0728-492a-af56-79e79c9cbe80 484851cd2d186af5a6413e496271868371954707
kogen-verification/db43ba17-6c0d-42b3-b3fd-b81d0ffd2863 6d08f7bac6bce2e19716ff52eef8eb105ddcf2db
kogen-review/9a4cbcbc-49d4-449d-b10c-4c7db287389e 2c475a2afca0be1a27bf90985501c929079d430a
kogen-build/7288518f-bfdd-49f5-bd1b-9e0dd6b0f1d1 4b2592968cae990a5baf1f555fec78901929346d
kogen-shaping/0cd5da0f-5d19-47e8-9a16-e6fe1d63cdb6 b69d49b500e0f17321d362aa6237c3db97882998
