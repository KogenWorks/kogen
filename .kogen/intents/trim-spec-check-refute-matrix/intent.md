# Reduce kogen/spec/check.sh Quint refute overhead

Slug: trim-spec-check-refute-matrix
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Reduce kogen/spec/check.sh Quint refute overhead

### Problem
`kogen/spec/check.sh` spawns 19 separate `refute` invocations, each launching a fresh Node + Quint `typescript` backend process with `--max-samples 3000 --max-steps 60`, dominating offline spec check latency.

### Need
Reduce `kogen/spec/check.sh` wall-clock time without weakening any `Safety` or non-vacuity assertion.

### Acceptance
1. Combine compatible `refute` checks or lower redundant sample/step ceilings where counterexamples are reliably found on recorded seeds.
2. `kogen/spec/check.sh` still verifies `Safety` and non-vacuity for all covered states in `shaping.qnt`, `build.qnt`, and `run_control.qnt`.
3. Total `spec/check.sh` wall-clock time is materially reduced and measured before/after.
