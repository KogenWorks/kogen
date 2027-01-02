# Fit review scenarios to the new review source

Slug: review-scenarios-fit-both-kogen-builds
Model: not applicable — only test setup, fixtures and one living spec line change
Acceptance:
- .kogen/intents/review-scenarios-fit-both-kogen-builds/acceptance.feature
- features/steps/review-scenarios-fit-both-kogen-builds__steps.js

With kogen-build `3ac8e1f6b1f3` or later an added file reaches the reviewer as one summary line and is read in the checkout, and a Build no longer shows the reviewer its own Intent folder. That behavior is intended. Three scenarios made their large review source out of added files and must make it out of changes to tracked files, so they pass with the component versions Kogen has now and with the new one:

- `spec/features/06-reviewing.feature`: "Oversized initial source remains complete and must reach the independent reviewer before approval" and "Altered pinned review source refuses before another tool or approval"
- `spec/features/claude-code-full-lineup.feature`: "Every hash-bound review source part is delivered completely before approval"

Changes:

- `test/acceptance/support/handlers.js`, setup of the `build-large-review-evidence` scripts: commit `large-source-1.txt` and `large-source-2.txt` with a short first text before approval. The builder then changes them, so their full text stands in the diff.
- `test/acceptance/support/handlers.js`, the check "the review request retains bounded complete pinned source evidence": compare the changed paths without the Build's own Intent folder `.kogen/intents/<slug>/` on both sides, and accept for an added file its whole text or its summary line.
- `test/acceptance/fixtures/claude/lineup-review-big.json`: append the large text to the tracked `README.md` instead of making a new file.
- `spec/features/claude-code-full-lineup.feature`: the scenario looks for the text in `README.md`.

## Decisions
- Only tests, fixtures and the living spec change; Kogen's own code and its component versions stay as they are, and `cli/go.mod` and `cli/go.sum` are unchanged. (decision: D1, round 1) (evidence: cli/go.mod; .kogen/project.yaml) (source: request)
- No other check in these scenarios is loosened or removed. (decision: D2, round 1) (evidence: test/acceptance/support/handlers.js; spec/features/06-reviewing.feature) (source: request)
- The summary line of an added file is matched as a whole line of the exact form `--- <path> (added; mode <mode>) (<bytes>B, <lines>L; read in checkout)`, with ` (from <origin>)` after the mode group when the catalog entry has an origin, and lines counted as newlines plus one for a last line without one. (decision: D3, round 1) (evidence: test/acceptance/support/handlers.js) (source: request)
- `sh test/suite.sh` passing is proved by the configured check `suite`, not by an acceptance step, because the whole suite does not fit the step time limit. (decision: D5, round 1) (evidence: .kogen/project.yaml; test/suite.sh) (source: request)
- The change to the large ChatGPT review source is made in the scenario setup alone: the builder's existing writes of `large-source-1.txt` and `large-source-2.txt` become changes once the setup commits those files. (decision: D6, round 1) (evidence: test/acceptance/support/handlers.js) (revises: D4 because the earlier wording named a file this change does not touch) (source: request)

## Source comparison
- Three named scenarios pass with current and new kogen-build: acceptance scenarios 1 and 2.
- Large source files committed before approval and then changed: Changes, first bullet; scenario 2.
- Path comparison without the own Intent folder, whole text or summary line: Changes, second bullet; scenarios 1 and 2.
- `README.md` instead of a new file: Changes, third and fourth bullets; scenarios 1 and 2.
- `sh test/suite.sh` passes, `cli/go.mod` and `cli/go.sum` unchanged: D5, D1 and scenario 3.
- Nothing is omitted or superseded.

## Proof size
No existing step runs living spec scenarios in a copy of Kogen that takes another component version, so one step file does that: it copies the checkout outside the repository, optionally takes the kogen-build revision there, packages it and runs only the three scenarios.

## Tests
- The large ChatGPT review source is made of changes to tracked files and stays complete: the two named scenarios of spec/features/06-reviewing.feature (scenario)
- The complete source check ignores the Build's own Intent folder and accepts an added file whole or as its summary line: the oversized source scenario of spec/features/06-reviewing.feature (scenario)
- The large Claude lineup review source is appended to README.md: the hash-bound review source scenario of spec/features/claude-code-full-lineup.feature (scenario)

## Feasibility
- none
