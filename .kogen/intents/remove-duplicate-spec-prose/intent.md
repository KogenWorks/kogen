# Remove duplicate spec/prose/ files in kogen

Slug: remove-duplicate-spec-prose
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Remove duplicate spec/prose/ files in kogen

### Problem
`kogen/spec/prose/` contains 11 markdown files (1,147 lines) that duplicate behavior already specified in `spec/quint/*.qnt` and `spec/features/*.feature`, creating drift risk and bloating review and shaping context.

### Need
Keep `spec/quint/*.qnt`, `spec/features/*.feature`, and the 1-page `spec/README.md` as the single source of truth without parallel prose files.

### Acceptance
1. Delete `spec/prose/` in `kogen` after verifying any still-needed normative rule is represented in `spec/features/*.feature`, `spec/quint/*.qnt`, or `spec/README.md`.
2. Update `spec/tools/check.mjs` and `spec/README.md` references to `spec/prose/` in the same change.
3. `spec/README.md` stays a concise 1-page index and `spec/check.sh` passes with zero broken prose references.
