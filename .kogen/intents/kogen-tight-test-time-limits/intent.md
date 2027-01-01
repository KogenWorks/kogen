# Widen timing waits in spec_check_test.go

Slug: kogen-tight-test-time-limits
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Widen timing waits in spec_check_test.go

Slug: kogen-tight-test-time-limits

### Problem
`cli/spec_check_test.go` uses short real-process timing bounds around 8 parallel stub subprocesses:
- `cli/spec_check_test.go:199` (`20s` deadline waiting for 8 pids to start)
- `cli/spec_check_test.go:221` (`20s` `time.After` waiting for `check.sh` to exit after SIGTERM)
- `cli/spec_check_test.go:225` (fixed `200ms` sleep before checking all 8 pids are gone)

### Need
Give startup and SIGTERM exit generous hang guards that name what they waited for, and poll for the pids to exit with a bounded deadline instead of a fixed `200ms` sleep. Keep every behaviour check (parallel launch, non-zero exit on SIGTERM, no surviving child pids).

### Acceptance
1. Delayed process start or exit under heavy CPU load does not cause a false failure.
2. A genuine hang still fails after a bounded wait and names what it waited for.
3. All existing behaviour assertions remain intact and `go test ./...` passes.
