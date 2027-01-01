# Ignore .kogen/runs/ directory

Slug: kogen-spec-only-migrate-runs
Model: not applicable — adding an entry to .gitignore has no state
Acceptance:
- .kogen/intents/kogen-spec-only-migrate-runs/acceptance.feature
- features/steps/kogen-spec-only-migrate-runs__steps.js

Add `.kogen/runs/` to `.gitignore` immediately after `.kogen/local/`. Keep `.kogen/intents/` in `cli/` and `docs/` unchanged until a library release moves Intents, and leave existing historical files under `.kogen/intents/` untouched.

## Decisions
- Only add `.kogen/runs/` to `.gitignore` and keep `.kogen/intents/` in `cli/` and `docs/` until a library release moves Intents, filed separately (constraint: Do not change .kogen/intents/ references in cli/ or docs/ in this change) (constraint: Only add .kogen/runs/ to .gitignore) (source: answer 1)
- Place `.kogen/runs/` on the line immediately after `.kogen/local/` in `.gitignore` (evidence: .gitignore) (source: request)
- Leave existing historical files under `.kogen/intents/` untouched (source: request)
- Only add .kogen/runs/ to .gitignore and keep .kogen/intents/ in cli/ and docs/ until a library release moves Intents, filed separately (decision: D1, round 1) (constraint: Do not change .kogen/intents/ references in cli/ or docs/ in this change) (constraint: Only add .kogen/runs/ to .gitignore) (assumption: Settled by caller answer 1) (source: request)
- Place .kogen/runs/ on the line immediately after .kogen/local/ in .gitignore (decision: D2, round 1) (evidence: .gitignore) (source: request)
- Leave existing historical files under .kogen/intents/ untouched (decision: D3, round 1) (assumption: Requested explicitly; no existing Intent file is modified by this change) (source: request)

## Source comparison
- Addressed: `.gitignore` gets `.kogen/runs/` right after `.kogen/local/` so Git ignores files under `.kogen/runs/`.
- Preserved: historical files under `.kogen/intents/` remain untouched.
- Preserved: existing `cli` unit and integration tests pass.
- Superseded by caller answer 1 (deferred to a separate move after a library release): migrating `.kogen/intents/` references in `KogenWorks/kogen` to `.kogen/runs/` after `kogen-coordinator` (`eef33cf8-f203-4e28-8b03-c184ae21544e`) and `kogen-shaping` (`446d67a6-4c34-4307-a950-2183d33624d0`), specifically `cli/facts.go`, the 21 test files matching `.kogen/intents` (`cli/*_test.go`, `cli/buildprogram/*_test.go`, `cli/consumes/kogen-build/*_test.go`, `cli/consumes/kogen-shaping/*_test.go`), and `docs/configuration.md`, `docs/getting-started.md`, `docs/troubleshooting.md`.

## Tests
- `.gitignore` lists `.kogen/runs/` immediately after `.kogen/local/` and Git ignores paths under `.kogen/runs/`: acceptance scenarios in `.kogen/intents/kogen-spec-only-migrate-runs/acceptance.feature` (scenario)
- Existing `cli` unit and integration tests pass: configured `suite` check in `.kogen/project.yaml` (existing)

## Feasibility
- none
