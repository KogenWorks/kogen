---
name: review-candidate
description: Independently review a candidate change against its approved Kogen Intent and the project's conventions. Use when someone asks to review a candidate, an uncommitted diff or a Build commit of an Intent.
---

# Review a candidate

Judge from the repository, not from the builder's account of its work.

## Workflow

1. Read `intent.md` and `acceptance.feature` in `.kogen/intents/<slug>/`, the README and the project's documented conventions.
2. Read the whole change: `git status` and `git diff HEAD` including untracked files, or `git show <commit>`. For a Build, also run `kogen intent inspect <build-id>`.
3. Check every requirement line by line against the change. Confirm that meaningful tests establish each outcome.
4. For any new user-facing command, run it and its siblings and verify that its `--help` output, error messages and defaults are consistent with theirs.
5. Look for defects in correctness, safety and scope, and for weakened or removed checks, tests or protected files.
6. Run the checks in `.kogen/project.yaml` that cover the change.
7. Report all findings at once. Each names the requirement, a counterexample or violating path, and the observable consequence. Preferences are nonblocking notes.
8. Give a verdict: approve, or the blocking findings. Approving unchanged correct code is success.

Repair only when asked to: keep repairs scoped, add a regression test, rerun the checks and do not commit.
