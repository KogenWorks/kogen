---
name: shape-intent
description: Turn a feature or fix request into a Kogen Intent with executable acceptance scenarios. Use when someone wants a change made in a Kogen project, asks to shape or revise an Intent, or hands over a request that has not been shaped yet.
---

# Shape an Intent

Needs an initialised project (`.kogen/project.yaml`); otherwise use the `qualify-build-project` skill.

## Workflow

1. Read the README, the code, callers and tests the request touches.
2. For a new user-facing command, inspect the existing `--help` output, sibling commands' error messages and their defaults, and state in Acceptance what the new command must do for each.
3. Write one problem per request into a file outside the repository, with three parts:
   - **Problem**: what is wrong or missing today.
   - **Need**: what must change, including what stays unchanged.
   - **Acceptance**: numbered checks that fail today and pass once the need is met.
   Keep the person's wording, scope and examples. State outcomes, not implementation.
4. Run `kogen intent check-request <file>`. Exit 5 means findings: fix them all and run it again.
5. Run `kogen intent shape <slug> <file>`.
6. If Shape prints numbered questions, answer them from the request and the repository; ask the person only for a choice neither settles. Send answers with `printf '1: a\n' | kogen intent shape <slug> -`.
7. Read `intent.md` and `acceptance.feature` in `.kogen/intents/<slug>/`. Every line of the request must be covered and nothing added.
8. To correct a ready Intent, run `kogen intent shape <slug> <correction-file> --revise <sha256>` with the full hash from the review card.
9. Hand over: report the scenario counts and that `kogen intent approve <slug>` is next.

Do not edit the generated Intent files by hand and do not implement the change.
