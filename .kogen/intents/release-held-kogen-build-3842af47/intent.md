# Expect the short builder brief in the spec

Slug: release-held-kogen-build-3842af47
Model: not applicable — only a spec scenario's assertions and spec prose change, with no state
Acceptance:

The Kogen release is held at the previous kogen-build because one spec scenario still expects the long first message. From kogen-build 3842af470241 every Build gets the short brief, which leaves out README.md, the testing rules and the source provenance line. That change is intended. This repository's spec must accept it so that the release can move the pin itself.

Change only files under `spec/`. Do not change `cli/go.mod`, `cli/go.sum`, `cli/loop-pin.json` or `cli/third_party/`, and do not move the kogen-build pin.

The work:

- In `spec/features/04-building.feature`, in the scenario `The builder starts directly with the approved Intent and project context` only, delete exactly these three steps on request 1: `And request 1 contains the text of the file "README.md"`, `And request 1 contains "Use the narrowest test that exercises the rule"` and `And request 1 contains "Source provenance: unavailable (legacy)"`. Keep every other step, tag and scenario unchanged, including the review request assertions of the next scenario.
- In `spec/prose/04-building.md`, rewrite LOOP-2 and the paragraph on a request Intent so they describe one short first message for every Build. It has the Intent's `intent.md`, `model.qnt` when present, the configured commands, the protected paths with the freeze rule, and short working rules. It has no `README.md`, testing rules, source line or file list. An Intent with an acceptance feature also gets that feature and its run line. The LOOP-5 command rules stay in the builder's role instructions. Keep the LOOP-2 text on dependency manifests, `AGENTS.md`/`CLAUDE.md` and Build diagnostics.
- Bring the other spec statements that say the builder gets these parts into line (see Decisions).

## Decisions
- The scenario loses only the three request 1 assertions for the dropped parts; every other assertion stays, including those of the review requests (evidence: spec/features/04-building.feature) (source: request)
- The kogen-build pin does not move here; the release moves it once this repository's tests accept the new brief (evidence: cli/go.mod; .kogen/project.yaml) (source: request)
- SET-6 in `spec/prose/01-project-setup.md` and the testing rules bullet in `spec/README.md` change with LOOP-2: shaping and the review of an Intent a model wrote still get `README.md` and the testing rules, and no Build puts them in its builder's first message. Keep the requirement ids and scenario tags (evidence: spec/prose/01-project-setup.md; spec/README.md) (source: request)
- E8 in `spec/reference/executor-contract.md` lists what an external harness gets as a builder task without README, testing rules or file list: the Intent, the acceptance feature when there is one, commands, protected paths and feedback (evidence: spec/reference/executor-contract.md) (source: request)
- The LOOP-8 sentence in `spec/prose/04-building.md` that names the testing rules' UI-evidence guidance cites REV-2 only, not LOOP-2, because the builder's first message no longer holds that text (evidence: spec/prose/04-building.md) (source: request)
- The sentence saying a command-line agent runs a request Intent with only the role text and a few tools is removed, not extended to every Build (evidence: spec/prose/04-building.md) (assumption: kogen-build 3842af470241, read from the module cache outside the checkout, no longer marks any builder brief as lean) (source: request)

## Source comparison
- Failing release line, request value: addressed by deleting the three steps.

```text
spec/features/04-building.feature:14 The builder starts directly with the approved Intent and project context
AssertionError [ERR_ASSERTION]: request 1 did not contain README.md
```

- Request acceptance commands, run from the repository root; each fails before and passes after.

```sh
! sed -n '/builder starts directly with the approved Intent/,/builder and independent reviewer windows/p' spec/features/04-building.feature | grep -qE '^ +And request 1 (contains the text of the file "README.md"|contains "Use the narrowest test|contains "Source provenance)'
! grep -q "the text of \`docs/testing-rules.md\` (SET-6), the root" spec/prose/04-building.md
```

- The second command holds backticks, which a one-time proof line cannot carry; its proof below matches each backtick with `.` and checks the same prose.
- `cli/go.mod` and `cli/go.sum` stay unchanged. `spec/prose/04-building.md` is updated as the request states.

## Tests
- The builder's first request is expected to hold only what the short brief keeps, and passes with the pinned kogen-build: the scenario `The builder starts directly with the approved Intent and project context` of `spec/features/04-building.feature`, run by the `suite` check (existing)
- The review requests are still expected to carry their parts: the scenario `Completed builder and independent reviewer windows reset locally` of the same feature, unchanged (existing)
- The spec prose stays well formed after the LOOP-2, SET-6 and E8 edits: `sh spec/check.sh`, part of the `suite` check (existing)

## One-time proofs
- dropped assertions are gone: `! sed -n '/builder starts directly with the approved Intent/,/builder and independent reviewer windows/p' spec/features/04-building.feature | grep -qE '^ +And request 1 (contains the text of the file "README.md"|contains "Use the narrowest test|contains "Source provenance)'`
- old long first message is gone from LOOP-2: `! grep -q "the text of .docs/testing-rules\.md. (SET-6), the root" spec/prose/04-building.md`

## Feasibility
- In a scratch copy with the three steps deleted, the scenario at `spec/features/04-building.feature:14` passed (20 steps) both with the pinned kogen-build 8849e92eea64 and with 3842af470241, so no other assertion of it needs to change. Observed by the external shaping session, not retained by Kogen.
- Both one-time proof commands exited 1 on the unchanged tree. Observed by the external shaping session.
