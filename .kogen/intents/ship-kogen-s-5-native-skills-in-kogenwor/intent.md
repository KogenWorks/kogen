# Ship Kogen's 5 native skills in KogenWorks/kogen

Slug: ship-kogen-s-5-native-skills-in-kogenwor
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### Ship Kogen's 5 native skills in KogenWorks/kogen

### Problem

`KogenWorks/kogen` does not ship any skills directory. Kogen's 5 native workflow skills (`shape-intent`, `build-intent`, `verify-intent`, `review-candidate`, and `qualify-build-project`) currently live only outside the repository, so users installing or using `KogenWorks/kogen` do not get the native skills for shaping intents, building intents, verifying intents, reviewing candidates, and qualifying build projects.

### Need

`KogenWorks/kogen` ships the 5 native Kogen skills (`shape-intent`, `build-intent`, `verify-intent`, `review-candidate`, `qualify-build-project`) directly in the repository.

### Acceptance

1. `KogenWorks/kogen` contains the 5 native skills: `shape-intent`, `build-intent`, `verify-intent`, `review-candidate`, and `qualify-build-project`.
2. Each shipped skill has a valid `SKILL.md` with clear triggers, workflow steps, and no personal or machine-specific paths.
3. Repository documentation or skill discovery surfaces reference the shipped skills.
