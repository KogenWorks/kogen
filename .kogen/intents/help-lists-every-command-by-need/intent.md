# List every Kogen command by need

Slug: help-lists-every-command-by-need
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### List every Kogen command by need

Slug: help-lists-every-command-by-need

### Problem
`kogen help` shows eight entries, and most of what Kogen does is hidden behind `intent` and `provider`. A fresh cheap agent asked for the right command from a customer's words got 18 of 22 needs right at least two times in three: "what have I built here, and what is still open?" sent it to `context`, and a fix made by hand to `intent resume`. Kogen used without Studio also gives no way to say what every build must follow.

### Need
- `kogen help` lists every command, including each `intent` and `provider` one, one line each, the need in everyday words and then the command, on one screen.
- `kogen help principles` tells the host agent how to interview the person: read the README and recent history, propose at most three principles, ask one question at a time (keep, change or drop), and write the kept ones to `PRINCIPLES.md` in the repository, committed only as the person allows.
- The help text is pinned in the program, the specification and the acceptance support; all change together. The interview steps are part of the program's help text.
- A new command cannot be added without appearing in the list: an ordinary check fails.

### Acceptance
1. `kogen help` shows a line for every command that has its own help page, and `help principles`.
2. Adding a command with a help page but no line makes the checks fail.
3. `kogen help principles` is accepted and prints the interview steps; other extra words after `help` stay usage errors.
4. The top help text in the specification and the acceptance support matches what is printed.
