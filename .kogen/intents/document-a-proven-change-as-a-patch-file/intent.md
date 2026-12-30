# Tell Kogen users to name a patch file

Slug: document-a-proven-change-as-a-patch-file
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Tell Kogen users to name a patch file

Slug: document-a-proven-change-as-a-patch-file

Depends-on: kogen-build/0c0dc5e9-c3bf-4f65-ba15-2b4b3114079d

### Problem
The getting-started guide, under "Landing a change you have already proven", tells the person to put the change on a branch of `origin` and to name the branch in the `kogen-commit` block. Kogen Build stops accepting a branch there: the block names a patch file in the checkout instead. Following the guide then ends in a refusal.

### Need
The guide describes what Build does: how to write the change as one patch file, how to get the root tree hash that goes beside the file name (the tree of HEAD with only the patch applied), what the landed commit holds, that the patch file is removed after a landing and kept after a refusal, when Build refuses, and how to try again. It no longer asks anyone to create or push a branch for this. Kogen as installed from this change on behaves as the guide says.

### Acceptance
1. The section names a patch file and no branch of `origin` in the block or in the steps.
2. A person who follows only that section, in a repository whose `origin` has only `main`, lands the change.
3. The section says that the patch file is not part of the landed commit, is removed after landing and stays after a refusal.


Landed prerequisites:
kogen-build/0c0dc5e9-c3bf-4f65-ba15-2b4b3114079d 5341c4407e81f32e5e309f3f3acee676f90c026c
