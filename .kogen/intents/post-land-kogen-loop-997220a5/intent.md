# Update kogen-loop to 997220a5

Slug: post-land-kogen-loop-997220a5
Model: not applicable — a component pin update has no meaningful state
Acceptance:
- .kogen/intents/post-land-kogen-loop-997220a5/acceptance.feature
- features/steps/post-land-kogen-loop-997220a5__steps.js

Kogen takes kogen-loop at exactly commit 997220a518646c3df94a20ba17d7c3f0e7c98d72: the copy in cli/third_party/kogen-loop, cli/loop-pin.json and cli/go.mod move together. `go build ./...`, `go vet ./...` and `sh test/suite.sh` pass, and `kogen provider list` names no Gemini model.

Behavior a person notices: none. The copy moves from 04852b87 (cli/go.mod still names the 18 December commit 79cf900bae06) to 997220a5, and only test files differ. The new kogen-loop test refuses a profile whose provider cannot be looked up.

After the sync cli/loop-pin.json names source_head 997220a518646c3df94a20ba17d7c3f0e7c98d72, source_state clean, 278 files and digest f1e73fb2770c04ebe710386956573f8f09bb195a5cd8e42fd994354d56aeff3e. Write the copy and the pin only with the sync script; do not edit them by hand.

TestInitHookKeepsIntentsOutOfCodeCommits failed on one machine whatever kogen-loop was used and is repaired since Kogen f590b226; this change leaves it alone.

This change edits protected file cli/go.mod: adopt kogen-loop 997220a51864.
This change edits protected file cli/go.sum: adopt kogen-loop 997220a51864.
This change edits protected file cli/loop-pin.json: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/conformance/process_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/conformance/provider_stream_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/conformance/shell_empty_handle_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/conformance/shell_lifecycle_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/contract/provider_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/contract/sys_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/provider/profiles_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/provider/response_budget_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/sys/sys_test.go: adopt kogen-loop 997220a51864.
This change edits protected file cli/third_party/kogen-loop/tools/shell_yield_test.go: adopt kogen-loop 997220a51864.

## Decisions
- Take kogen-loop in as earlier updates did: run `sh packaging/sync-kogen-loop.sh <dir>` on a clean checkout of https://github.com/KogenAI/kogen-loop.git at 997220a518646c3df94a20ba17d7c3f0e7c98d72, and set the cli/go.mod requirement to v0.0.0-20270101222742-997220a51864. cli/go.sum has no kogen-loop line because of the replace directive, so it gains none (decision: D1, round 1) (evidence: packaging/sync-kogen-loop.sh; cli/go.mod; cli/go.sum; cli/loop-pin.json) (source: request)
- A person notices no behavior change: since the copy Kogen compiles (04852b87e2dc26e3a1083ff16d3bc50a6c91b7e2) only kogen-loop tests changed, and the Gemini profile added and removed in between never reached Kogen. The living spec and docs stay as they are (decision: D2, round 1) (evidence: cli/loop-pin.json; spec/features/08-chatgpt.feature) (assumption: The commit comparison was made in a clone of kogen-loop outside this checkout) (source: request)
- `sh test/suite.sh` is proved by the configured suite check and not by an acceptance step, because it runs far longer than one acceptance step may (decision: D3, round 1) (evidence: test/suite.sh) (source: request)

## Source comparison
- addressed: move the kogen-loop pin to exactly 997220a518646c3df94a20ba17d7c3f0e7c98d72 with the copy in cli/third_party/kogen-loop; prose and first scenario.
- addressed: update pin, checksums, tests and living spec together; the pin digest and copied tests move, and the living spec needs no edit (D2).
- addressed: name behavior a person notices; none.
- addressed: `go build ./...` and `go vet ./...` pass; second scenario. `sh test/suite.sh` passes; configured suite check (D3).
- addressed: `kogen provider list` names no Gemini model; third scenario.
- addressed: TestInitHookKeepsIntentsOutOfCodeCommits is already repaired; no change.
- addressed: the three protected-file lines are repeated; further lines cover the copied files that change.

## Tests
- The in-tree copy is exactly what the pin names: TestLoopPin in cli/loop_pin_test.go (existing)
- The interfaces Kogen consumes from kogen-loop still hold: cli/consumes/kogen-loop (existing)
- Kogen builds, vets and passes its suite with the new copy: sh test/suite.sh (existing)
- The provider list holds only the ChatGPT and Claude profiles: spec/features/08-chatgpt.feature (existing)

## Feasibility
- none
