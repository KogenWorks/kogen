# kogen-loop specification

This folder is the living specification of `kogen-loop`, run on every Build by the configured `spec` check (`sh spec/check.sh`).

`kogen-loop` provides two caller surfaces with shared execution semantics:

1. **Process protocol (`kogen-loop/v1`)**: `kogen-loop capabilities --json`, `kogen-loop version`, and `kogen-loop run --task FILE|-`, emitting gapless JSON Lines events on stdout and checking a required shell `goal` after every turn.
2. **Go library (`loop/v1`)**: packages `api`, `loop`, `tools`, `provider`, and `sys` for verified goal loops, session transcripts, context condensation, root-contained read tools, file and shell tools, process-group custody, provider transport/credentials, and request budgets.

## Structure

- [spec/README.md](README.md) — map of the specification and how to run it
- [spec/prose/01-cli-and-protocol.md](prose/01-cli-and-protocol.md) — CLI surface, strict task decoding, event stream, transcript resume, deadline, and signals (`CLI-1`..`CLI-5`)
- [spec/prose/02-goal-loop-and-context.md](prose/02-goal-loop-and-context.md) — `GoalLoop` verification, bounded stall/inactivity recovery, tool overlap, context condensation, usage, snapshot, and cut-read recovery (`LOOP-1`..`LOOP-5`)
- [spec/prose/03-tools-and-custody.md](prose/03-tools-and-custody.md) — root-contained reads, `write_file`, `replace_text`, `list_files`, `search_text`, 16384-byte result cut, shell handles, and process-group custody (`TOL-1`..`TOL-5`)
- [spec/prose/04-provider-and-budgets.md](prose/04-provider-and-budgets.md) — credentials, origin binding, `managed_access`, `RequestBudget`, `ToolChoice`, strict schemas, `ResponseBudget`, `Retry-After`, visible output limit, and documentation bounds (`PRV-1`..`PRV-5`)
- [spec/features/01-cli-and-protocol.feature](features/01-cli-and-protocol.feature) — executable scenarios for `CLI-1`..`CLI-5`
- [spec/features/02-goal-loop-and-context.feature](features/02-goal-loop-and-context.feature) — executable scenarios for `LOOP-1`..`LOOP-5`
- [spec/features/03-tools-and-custody.feature](features/03-tools-and-custody.feature) — executable scenarios for `TOL-1`..`TOL-5`
- [spec/features/04-provider-and-budgets.feature](features/04-provider-and-budgets.feature) — executable scenarios for `PRV-1`..`PRV-5`
- `spec/gherkin_test.go`, `spec/spec_test.go`, `spec/tools_provider_test.go` — zero-dependency Go runner (`//go:build spec`, so `go test ./...` does not run it twice)
- `spec/check.sh` — offline entrypoint run by the `spec` check

## Running it

```sh
sh spec/check.sh
```

`spec/check.sh` runs `go vet -tags spec ./spec` and `GOFLAGS=-trimpath go test -count=1 -tags spec ./spec`. Everything runs offline against local `httptest` servers, temporary directories, and a freshly built `cmd/kogen-loop` binary. The runner also verifies that every file in `spec/prose/` and `spec/features/` is listed here, every prose requirement ID is unique and covered by a tagged scenario, every step binds to exactly one step definition, and no step definition is unused.

## No separate Quint model

`spec/check.sh` runs no Quint model. Four historical Intent models remain under `.kogen/models/`, and every lasting state-machine and protocol invariant of `kogen-loop` (verified goal completion, bounded stall and single-inactivity recovery, unhooked tool overlap, context condensation, cut-read recovery across resume, bounded shell handle lifecycles, process-group custody, origin-bound credentials, `managed_access` monotonic expiry, and `RequestBudget` limits and reservations) is exercised directly against the real Go packages and built CLI binary by the executable Gherkin scenarios above. Keeping `spec/check.sh` pure Go avoids adding Quint startup latency to a fast check suite and avoids requiring `quint` on `PATH` during direct check reruns.

## Out of scope here

Live provider network calls, interactive OAuth browser/device logins, real multi-minute wall-clock silence timers (first-byte/idle/30-minute budgets), Linux `/proc` `hidepid` kernel observation paths, and host supervisor death-after-`SIGKILL` escalation are not stated as scenarios here.
