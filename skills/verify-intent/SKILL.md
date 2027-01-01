---
name: verify-intent
description: Check with evidence that a Kogen Intent is met by a built or hand-made change, or diagnose a retained Shape draft. Use when someone asks whether an Intent is done, to verify a Build, or to recheck a draft that Shape refused.
---

# Verify an Intent

For a draft that Shape kept but did not make ready, run `kogen intent recheck <slug>` and report its result; a pass grants neither readiness nor approval.

## Workflow

1. Read `intent.md` and `acceptance.feature` in `.kogen/intents/<slug>/`. The request is the contract.
2. Find the Build with `kogen intent list` and read its evidence with `kogen intent inspect <build-id>`.
3. Confirm the evidence belongs to the tree you are judging (same commit or candidate). Older evidence proves nothing.
4. In a clean checkout of that tree, run `commands.setup` and then every entry of `commands.checks` from `.kogen/project.yaml`, unchanged. Do not run `commands.fix`.
5. For each numbered Acceptance line, name the scenario or observation that shows it, and exercise the behaviour through its real command, UI or API where the evidence does not.
6. Report every line as met, not met or not verifiable, with the command and observed result. A run that executed zero tests is not a pass.

Do not change code, scenarios or checks while verifying.
