# Kogen shape malformed error code

Slug: kogen-shape-malformed-error-code
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### kogen-shape-malformed-error-code

### Problem
The acceptance scenario `Missing and malformed structured Shape submissions stop without publication or commit` in `spec/features/claude-code-full-lineup.feature:149` fails when `kogen-shaping` `11b2b25ca13d` (item `5712abe4`, which removed the fixed 6-round cap) is used. The scenario runs `kogen intent shape is-even -` with fake claude script `lineup-shape-malformed` and asserts `stdout contains "shape/incomplete_package"`. With `kogen-shaping` `11b2b25ca13d`, the run stops without publication or commit and prints `candidate/executor_round_limit: the executor used its 5 rounds without a verified, reviewed candidate; the candidate is left in place` followed by `submit takes exactly one of a non-empty questions list, a non-empty files list, or a blocked report` and `received: files (text)`.

### Need
Update `spec/features/claude-code-full-lineup.feature:149` so it accepts the new `candidate/executor_round_limit` outcome (while still verifying that it stops without publication or commit and explains what is wrong with the submission) and passes both with the currently pinned `kogen-shaping` (`b69d49b500e0`) and with `kogen-shaping` `11b2b25ca13d`.

### Acceptance
- `Missing and malformed structured Shape submissions stop without publication or commit` in `spec/features/claude-code-full-lineup.feature` passes against the currently pinned `kogen-shaping`.
- The same scenario passes against `kogen-shaping` `11b2b25ca13d`.
