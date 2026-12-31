# Wait longer for the scripted dev server

Slug: post-land-kogen-build-5a60c4fb
Model: not applicable — a test fixture change with no product state
Acceptance:
- .kogen/intents/post-land-kogen-build-5a60c4fb/acceptance.feature
- features/steps/post-land-kogen-build-5a60c4fb__steps.js

The post-land check of `kogen` `main` (a526f391c112, base `a526f391c1122b6f19f11cac2d971643a89ccc44`) with newly landed `kogen-build` commit `5a60c4fb1022fe9ada93b847efdf64033e917dfe` (`5a60c4fb1022`) failed on host `macbook-pro`, failure-signature `04bad2c14de9`:

```text
1) The builder runs a dev server in the background, reads it and stops it; nothing survives the Build # ../../spec/features/04-building.feature:92
```

The failed step is the `curl` result not containing `200`.

Cause: the fault is in `kogen`'s test fixture, not in `kogen-build`. The scripted builder gives its dev server only a few seconds to start before the asserted `curl`, which a loaded host can exceed.

Outcome: the scripted builder waits long enough for a dev server that starts slowly, and the wait still ends within one shell call. The scenario's commands it asserts and its expected results stay the same. No product code changes; `cli/go.mod` and `cli/go.sum` stay as they are.

This change edits protected file test/acceptance/support/fake-servers.js: the scripted builder's wait for its dev server lives there.

The `build-with-background-server` row of `spec/features/STEPS.md` quotes that wait and changes with it. The suite's process watcher holds each scripted `curl` until it finds the same arguments in the command text, so keep the `curl` arguments literal.

Required outcome: `go build ./...`, `go vet ./...`, and `sh test/suite.sh` pass on `kogen` `main` with `kogen-build` `5a60c4fb1022`. The full suite takes longer than an acceptance step may run, so the Build runs `sh test/suite.sh` once itself with that commit: in a disposable clone outside the checkout that holds this change, with `cli/go.mod` and `cli/go.sum` there set to `v0.0.0-20261230124831-5a60c4fb1022`. Commit nothing from that clone.

## Decisions
- Fix the dev server scenario in kogen by letting the server take a free port and waiting until it reports it; kogen-build is not at fault (decision: D1, round 1) (evidence: test/acceptance/support/fake-servers.js; spec/features/04-building.feature) (assumption: The failing log shows only that curl did not return 200, not whether the shared port or a slow server start caused it; git in the sibling kogen-build checkout showed no change to shell handling between 7570a5ad02ff and 5a60c4fb1022) (source: request)
- Keep cli/go.mod and cli/go.sum on the pinned kogen-build; kogen main is not moved back to the older commit 5a60c4fb1022 (decision: D2, round 1) (evidence: cli/go.mod) (assumption: git in the sibling kogen-build checkout showed 5a60c4fb1022 to be an ancestor of the pinned f86c1b9fb1a0) (source: request)
- Fix the scenario only by giving the scripted builder a much longer wait for its dev server, on the same port and with the same asserted commands; kogen-build is not at fault (decision: D3, round 4) (evidence: test/acceptance/support/fake-servers.js)  (revises: D1 because a port read at run time leaves the scripted curl held for ever by the process watcher of the suite) (assumption: A slow server start on a loaded host is taken as the cause; scratch runs of the scenario with a delayed server start failed with the current wait and passed with a 400-try wait) (source: request)

## Source comparison
- addressed: investigate why `kogen` `main` fails with `kogen-build` `5a60c4fb1022`; the cause above.
- addressed: fix the incompatibility in `kogen` (tests and living spec together); D3.
- addressed: report blocked if the fault is in `kogen-build`; it is not (D3).
- omitted: updating `cli/go.mod` and `cli/go.sum`; not needed (D2).
- addressed: `go build ./...`, `go vet ./...`, and `sh test/suite.sh` pass on `kogen` `main` with `kogen-build` `5a60c4fb1022`; acceptance covers build, vet and the failing scenario, and the Build runs the suite as stated above.

## Tests
- the dev server scenario passes when the server starts slowly: the scenario `The builder runs a dev server in the background, reads it and stops it; nothing survives the Build` in `spec/features/04-building.feature` (existing)

## Feasibility
- none
