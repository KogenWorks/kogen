---
name: build-intent
description: Approve a shaped Kogen Intent and run its Build through to one landed commit, including recovery of a stopped Build. Use when someone asks to build, approve, land or resume an Intent.
---

# Build an Intent

Needs a shaped Intent (otherwise use the `shape-intent` skill), a clean committed tree and a provider login.

## Workflow

1. Run `kogen intent approve <slug>`. It prints the review card and exits 5 without approving.
2. Show the card to the person, including any `Allowed protected edits`. Approve with `kogen intent approve <slug> <sha256>` only when they, or authority they already gave you, approve that exact card.
3. Run `kogen intent preflight <slug>` and fix every reported prerequisite.
4. Run `kogen intent build <slug>` and wait for it to finish. Do not edit the checkout while it runs, and do not commit for it: Kogen makes the commit.
5. If it stops, read its last lines and `kogen intent inspect <build-id>`, then:
   - provider failure, login expiry or interrupt: `kogen intent resume <build-id>`;
   - protected-file contradiction: `kogen intent recover <build-id> --output <new-directory>`, then revise with the `shape-intent` skill;
   - `no_progress`: correct the tree, run `kogen intent resume-corrected <build-id>` to read the plan, then `kogen intent resume-corrected <build-id> <plan-sha256>`.
6. Report the landed commit, checks and review verdict, or the exact stop reason and next command.

Never weaken checks, scenarios or protected files to get a Build through.
