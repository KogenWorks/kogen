# Make Kogen's own checks finish in 400 seconds

Slug: kogen-own-checks-under-400-seconds
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Make Kogen's own checks finish in 400 seconds

Slug: kogen-own-checks-under-400-seconds

### Problem

Kogen's own suite has got slower. On the Mac Studio, run alone: 394 seconds on 13 to 15 December, 465 seconds on 30 December. Nobody has named the cause. Every change still passes, so nothing shows the slowdown.

### Need

Kogen's suite runs as fast as it did in mid-December, and the cause of the slowdown is removed. Every test and scenario that exists today keeps running and passing, with the same assertions.

### Acceptance

1. On the Mac Studio alone, with load per core below 0.6, the suite finishes in under 400 seconds with every layer passing.
2. The change's record names the cause and gives the measured seconds before and after.
3. The number of Go test functions and spec scenarios that run and pass is not lower than before the change.
4. No test or scenario is removed, skipped or weakened.
