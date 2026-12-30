# Kogen git shim mac

Slug: kogen-git-shim-mac
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-git-shim-mac

### Problem

On macOS, `/usr/bin/git` is an `xcode-select` shim that resolves the developer directory on every invocation (measured on Mac Studio: 15.4 ms per `git rev-parse` vs 4.6 ms for `xcrun -f git`, 5.7 ms for `/opt/homebrew/bin/git`, and 1.9 ms for `/usr/bin/true`). Kogen and its project checks invoke `git` thousands of times. In `kogen-shaping`, `go test -count=1 ./...` timed out at `600.139s` (`real 635.56s`, load `8.99->24.05`), and two runs with a symlinked `git` first in `PATH` also timed out at `600.200s` (`real 601.25s`) and `600.130s` (`real 601.48s`).

### Need

On macOS, when `git` in `PATH` resolves to `/usr/bin/git`, Kogen resolves the real `git` once via `xcrun -f git` and uses it for its own `git` calls and for project checks, without breaking check reuse keys (`ToolchainIdentity`) across runs. Nothing changes on Linux, when another `git` appears earlier in `PATH`, or when Xcode / Command Line Tools are absent (the plain error stays). No setting or switch.

### Acceptance

1. On macOS when `git` resolves to `/usr/bin/git` and `xcrun -f git` succeeds, Kogen resolves the real `git` once and uses it for its own `git` invocations and for project checks.
2. Check reuse keys (`ToolchainIdentity`) remain deterministic across runs and resumes.
3. On Linux, when another `git` is earlier in `PATH`, or when `xcrun -f git` is unavailable, behavior is unchanged and the plain error stays.
