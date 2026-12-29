# Kogen baseline installed test ledger

Slug: kogen-baseline-installed-test-ledger
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-baseline-installed-test-ledger

### Problem
`TestBaselinePerBaseInstalled` and `TestBaselinePackagingIsolation` in `cli/buildprogram/baseline_installed_test.go` fail when `kogen-shaping` `5e0760c` ("Shape shares host check ledger") is used. Both tests run three `kogen intent build` invocations in a fresh temp repo and assert that the first invocation executes the baseline `closed` command (`baselineCommands(first) == 1`) with no `baseline_reuse_receipt` event. With `kogen-shaping` `5e0760c`, the first invocation reuses a host-level check ledger entry (`event:check_reuse`, `baseline reused: closed ...`), so `baselineCommands(first)` is `0` and the test fails.

### Need
Isolate or update `TestBaselinePerBaseInstalled` and `TestBaselinePackagingIsolation` in `cli/buildprogram/baseline_installed_test.go` so they pass both with the currently pinned `kogen-shaping` (`b69d49b500e0`) and with `kogen-shaping` `11b2b25ca13d` (which includes `5e0760c`).

### Acceptance
- `go test -count=1 -run '^(TestBaselinePerBaseInstalled|TestBaselinePackagingIsolation)$' ./buildprogram` passes in `cli/` against the currently pinned `kogen-shaping`.
- The same tests pass against `kogen-shaping` `11b2b25ca13d`.
