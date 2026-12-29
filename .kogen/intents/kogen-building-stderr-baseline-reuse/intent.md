# Kogen building stderr baseline reuse

Slug: kogen-building-stderr-baseline-reuse
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-building-stderr-baseline-reuse

### Problem
Two acceptance scenarios in `spec/features/04-building.feature` fail when `kogen-shaping` `5e0760c` ("Shape shares host check ledger") is used:
1. `Progress goes to stderr and the result to stdout` (`spec/features/04-building.feature:162`) asserts `stderr contains "kogen: checking test before the Build changes anything"`.
2. `Project commands can run Kogen's own Quint through KOGEN_NODE and KOGEN_QUINT` (`spec/features/04-building.feature:174`) asserts `stderr contains "kogen: checking quint before the Build changes anything"`.

With `kogen-shaping` `5e0760c`, the host check ledger reuses the baseline and stderr prints `kogen: baseline reused: test ...` and `kogen: baseline reused: quint ...` instead of `kogen: checking <name> before the Build changes anything`.

### Need
Update those two scenarios (or their test isolation) in `spec/features/04-building.feature` so they pass both with the currently pinned `kogen-shaping` (`b69d49b500e0`) and with `kogen-shaping` `11b2b25ca13d` (which includes `5e0760c`).

### Acceptance
- Both scenarios in `spec/features/04-building.feature` pass against the currently pinned `kogen-shaping`.
- Both scenarios pass against `kogen-shaping` `11b2b25ca13d`.
