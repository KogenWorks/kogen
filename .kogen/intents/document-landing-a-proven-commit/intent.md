# Document landing a proven commit

Slug: document-landing-a-proven-commit
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### document-landing-a-proven-commit
Depends-on: kogen-build/46406d54-8675-45c9-8c18-1f7cfe7c2a2d

### Problem

Kogen can land an already proven commit with no builder model, but its getting-started guide does not say how.

### Need

Fetch branch `lab/document-proven-commits` (one commit on af72aa19f3264d652e97b744882f3dd096ad38f5, root tree `024a128c5ec5038971916acb2da3828271bd35b9`) and apply its changes to the working tree, uncommitted, with `git diff --binary af72aa19f3264d652e97b744882f3dd096ad38f5 FETCH_HEAD | git apply`; write nothing else. It adds one section to `docs/getting-started.md`.

Unchanged: everything else.

### Acceptance

Fails on main and passes after, run from the repository root. `make check` stays green.

- The guide explains it: `grep -qF '### Landing a change you have already proven' docs/getting-started.md`


Landed prerequisites:
kogen-build/46406d54-8675-45c9-8c18-1f7cfe7c2a2d 1e514428753a4e6d9dde0f566d03ad7d3df5c21b
