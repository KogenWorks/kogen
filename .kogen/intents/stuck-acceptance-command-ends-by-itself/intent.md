# End a stuck acceptance command by itself

Slug: stuck-acceptance-command-ends-by-itself
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### End a stuck acceptance command by itself

Slug: stuck-acceptance-command-ends-by-itself

### Problem
A kogen command in Kogen's acceptance suite that never finishes is waited for forever. On 30 December one test Build ran over 90 minutes, the Kogen release stood behind it, and nothing named the stuck scenario.

### Need
A generous hang guard ends such a command, names the scenario and command, and stops what it started. The limit lies far above the slowest good run ever recorded: the whole release checks took 126 minutes on 23 December, so allow one command at least 4 hours. No 15-minute default returns: work still progressing normally is never stopped. The test that now requires no limit may change.

### Acceptance
1. A command that never finishes fails its scenario at the stated limit.
2. The failure names the scenario and command.
3. None of its processes keeps running.
