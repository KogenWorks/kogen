# Fail kogen init when install check fails

Slug: n-init-fails-when-install-fails
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Fail kogen init when install check fails

Slug: n-init-fails-when-install-fails

### Problem

When `kogen init` finishes initializing a project, it runs the readiness checks and prints the readiness lines, including the install check. If the install did not run or the install check fails, `kogen init` still exits with code 0.

### Need

Make `kogen init` exit with a non-zero exit code when the install readiness check fails, while keeping the existing readiness output.

This replaces the earlier rule that a failing readiness line never changes the exit code, for the install check only. A failing line of any other check still leaves the exit code as it is. The project files that init wrote stay in place.

### Acceptance

- Running `kogen init` on a project when the install did not run or the install readiness check fails prints the readiness output and exits with a non-zero exit code.
- Running `kogen init` when the install readiness check passes continues to exit 0.
