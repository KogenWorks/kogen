# Drop context index consumer steps

Slug: drop-context-index-consumer-steps
Model: not applicable — pure removal of unused acceptance scenarios and step harness code with no state transitions
Acceptance:

Stop this repository from naming or calling `BuildContextIndex`, `ExcerptOf`, or `ContextOptions` from `github.com/KogenAI/kogen-shaping/shape`, so that no tracked file under `features` or `cli` references those symbols.

In the earlier `compact-shaping-context` Intent, remove the two synthetic index and excerpt scenarios (`Common words and licences do not fan out bodies` and `Explicit excerpts reference the index without repeating entries`) from `.kogen/intents/compact-shaping-context/acceptance.feature`, together with the step definitions (`I inspect the compact context corpus through the native renderer` and `I render explicit compact context excerpts`) and the Go renderer harness (`rendererSource`, `corpus`, `renderer`, `sortKeys`, `suppliedBytes`, `measuredNatively`) in `features/steps/compact_shaping_context_steps.js` that serve only them. Apply the approved replacements for `.kogen/intents/compact-shaping-context/acceptance.feature` and `features/steps/compact_shaping_context_steps.js`.

Leave the other two scenarios of `compact-shaping-context` (`Default sequential Shape retains full settled context` and `Refine preserves exact originals and proposals`) and the step code they use untouched; repairing or removing them is outside this change and they are not required to pass. Keep `kogen-shaping` at its currently pinned version in this repository (`cli/go.mod` and `cli/go.sum` are untouched), and keep all configured checks (`format`, `compile`, `test`, `no-home-paths`, `suite`) passing unchanged.

## Decisions
- No tracked file under features or cli names BuildContextIndex, ExcerptOf or ContextOptions; remove only the two synthetic scenarios and the step definitions and Go renderer harness that serve only them. (decision: D1, round 1) (constraint: Remove Common words and licences do not fan out bodies and Explicit excerpts reference the index without repeating entries from .kogen/intents/compact-shaping-context/acceptance.feature and their exclusive step code and Go harness from features/steps/compact_shaping_context_steps.js) (constraint: Keep Default sequential Shape retains full settled context and Refine preserves exact originals and proposals and the step code they use unchanged) (evidence: .kogen/intents/compact-shaping-context/acceptance.feature; features/steps/compact_shaping_context_steps.js) (source: request)
- Keep kogen-shaping pinned at its current version in this repository and keep all configured checks passing without changing any other file. (decision: D2, round 1) (constraint: Do not modify cli/go.mod, cli/go.sum, or any file outside the two compact-shaping-context acceptance files) (evidence: test/suite.sh) (source: request)

## Source comparison
- addressed: no tracked file under `features` or `cli` names `BuildContextIndex`, `ExcerptOf`, or `ContextOptions` — verified by one-time proof `no-context-index-symbols` and replacement of `features/steps/compact_shaping_context_steps.js`.
- addressed: remove `Common words and licences do not fan out bodies` and `Explicit excerpts reference the index without repeating entries`, plus the step code and Go program parts that serve only them — verified by one-time proofs `synthetic-scenarios-removed` and `synthetic-steps-removed` and replacements of `.kogen/intents/compact-shaping-context/acceptance.feature` and `features/steps/compact_shaping_context_steps.js`.
- addressed: leave `Default sequential Shape retains full settled context`, `Refine preserves exact originals and proposals`, and the step code they use unchanged; keep `kogen-shaping` pinned as-is and configured checks passing — preserved in the exact replacement files and covered by existing configured checks.
- omitted: none.

## Tests
- No tracked file under features or cli names BuildContextIndex, ExcerptOf or ContextOptions: one-time proof no-context-index-symbols verifies absence across features and cli (regression)
- Synthetic index and excerpt scenarios and their exclusive step definitions and Go renderer harness are removed from compact-shaping-context while the other two scenarios remain untouched: one-time proofs synthetic-scenarios-removed and synthetic-steps-removed verify removal against the approved file replacements (regression)
- Existing repository behavior and configured checks remain unchanged with kogen-shaping pinned at its current version: configured checks format, compile, test, no-home-paths and suite pass unchanged (existing)

## One-time proofs
- no-context-index-symbols: `! grep -rqE 'BuildContextIndex|ExcerptOf|ContextOptions' features cli`
- synthetic-scenarios-removed: `! grep -qE 'Common words and licences do not fan out bodies|Explicit excerpts reference the index without repeating entries' .kogen/intents/compact-shaping-context/acceptance.feature`
- synthetic-steps-removed: `! grep -qE 'I inspect the compact context corpus through the native renderer|I render explicit compact context excerpts|rendererSource' features/steps/compact_shaping_context_steps.js`

## Feasibility
- none
