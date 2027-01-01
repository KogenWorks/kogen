# Split suite check by changed paths

Slug: split-suite-check-by-changed-paths
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Split suite check by changed paths

Repo: `KogenWorks/kogen`

### Problem
`kogen:suite` is the single slowest check across the last 30 completed runs: 4 executions, mean `695.4s`, max `1,053.7s`, sum `2,781.7s` (nearly 28% of all `verifying` wall time).

### Need
Partition `kogen:suite` into scoped sub-checks or change-mapped package runs so edits only execute affected test targets during build verification, keeping the full suite for release qualification.

### Acceptance
1. Changing a single package runs only its mapped sub-check during `verifying`.
2. Mean `kogen:suite` wall time for scoped changes drops significantly while full-suite release checks remain intact.
