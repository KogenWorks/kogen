# Exclude .kogen/intents from code commits

Slug: exclude-kogen-intents-from-code-commits
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Exclude .kogen/intents from code commits

### Problem
Code commits in repositories using Kogen can include `.kogen/intents/` artifacts alongside source changes, polluting git history with local intent state.

### Need
Prevent `.kogen/intents/` from being staged or committed with code commits by default.

Made-up passwords, tokens and keys in tests and step files contain the word `placeholder`, so that Kogen's check for secrets can tell them from real ones.

### Acceptance
1. Repositories initialized or updated by `kogen` ignore `.kogen/intents/` or exclude it from code commit staging.
2. Attempting to commit code changes does not include `.kogen/intents/` files.
3. Existing tests pass and a new test verifies `.kogen/intents/` is excluded from code commits.
