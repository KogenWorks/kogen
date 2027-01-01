# Check user entry points for new CLI commands

Slug: check-user-entry-points-for-new-cli-comm
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Check user entry points for new CLI commands

### Problem

When adding a new user-facing command to Kogen, shaping and review workflows do not explicitly require checking existing user entry points (`--help` output, sibling command error messages, and default behaviors). As a result, new commands can ship with inconsistent help text, mismatched error guidance, or unexpected default behavior relative to sibling commands.

### Need

Kogen shaping and review workflows require checking existing user entry points (`--help`, sibling errors, and defaults) whenever a new user-facing command is added.

### Acceptance

1. Kogen shaping guidance requires inspecting `--help`, sibling command error messages, and defaults when shaping a new user-facing command.
2. Kogen candidate review guidance requires verifying `--help`, sibling command error messages, and defaults for any new user-facing command.
3. Both checks are part of the standard shaping and review checklists.
