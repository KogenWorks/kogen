---
name: qualify-build-project
description: Check that a repository is ready for Kogen Builds and report every blocker. Use when someone wants to adopt Kogen in a project, asks whether a project can be built with Kogen, or Builds there fail on setup or checks.
---

# Qualify a project for Builds

## Workflow

1. Confirm a Git repository with a clean tree and a Git identity, `kogen version`, and a login in `kogen provider list` (sign in with `kogen provider login`).
2. Without `.kogen/project.yaml`, run `kogen init`. It commits `.kogen/project.yaml` and `.kogen/models.yaml`, so say so first.
3. Review `.kogen/project.yaml`: `setup` prepares a fresh clone, `checks` cover format, build and tests, nothing init left out is needed, `acceptance` runs Cucumber, and `protect` lists the check settings.
4. In a fresh clone, run every `setup` command and then every check. Record each failure; do not stop at the first.
5. Check that each test check executed more than zero tests and that services it needs are started or documented.
6. Check that the README states the project's purpose, how to run and check it, and its conventions.
7. If an Intent exists, run `kogen intent preflight <slug>`.
8. Report qualified or not qualified, with every blocker, its evidence and its fix.

Do not clean up the whole project first, and never drop or weaken a check to qualify it.
