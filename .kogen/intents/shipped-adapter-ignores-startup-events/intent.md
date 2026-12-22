# Ignore unknown startup events in shipped adapter

Slug: shipped-adapter-ignores-startup-events
Model: not applicable — one more case in an existing switch; the round's states and transitions stay the same
Acceptance:
- .kogen/intents/shipped-adapter-ignores-startup-events/acceptance.feature
- features/steps/shipped-adapter-ignores-startup-events__steps.js
- features/steps/shipped-adapter-ignores-startup-events__driver/observe_test.go

A Shape or Build round through the claude-code executor fails when the agent program prints a system event with an unknown subtype before its init event: `executor/protocol: the first event was "system/dev_intent", not system/init`. Shape and Build use this repository's own adapter in `cli/internal/claudecode`, which did not get the fix that the adopted kogen-executor component already has.

The change replaces that refusal in `lineReceived` in `cli/internal/claudecode/stream.go`: such an event is counted with the existing `ignore` method, as after init, and otherwise skipped. The round goes on and still waits for init. Add the Go test `TestEventsBeforeInit` in the new file `cli/internal/claudecode/stream_test.go`.

Unchanged: the documented startup events before init, the refusal of any other event type before init, a stream that ends without init does not succeed, the checks on the init event in `gate`, the handling of events after init and after the result, malformed lines, the limits of the ignored-event record, `cli/go.mod` and `cli/go.sum`.

## Decisions
- Before init, lineReceived in cli/internal/claudecode/stream.go counts a system event of any subtype other than init, hook_started, hook_response and plugin_install with the existing ignore method, skips it and still waits for init (decision: D1, round 1) (constraint: compact_boundary before init is only ignored and counted and emits no executor_context_compacted event) (constraint: No setting is added) (evidence: cli/internal/claudecode/stream.go) (source: request)
- hook_started, hook_response and plugin_install before init stay accepted and uncounted, and an event before init whose type is not system still fails the round with reason protocol and the present detail text (decision: D2, round 1) (constraint: The init gate, the handling after init and after the result, malformed lines, the limits of the ignored-event record, cli/go.mod and cli/go.sum stay unchanged) (evidence: cli/internal/claudecode/stream.go; cli/go.mod) (source: request)
- The Go test TestEventsBeforeInit is added in the new file cli/internal/claudecode/stream_test.go and feeds lines to a roundRun as TestOrganizationPolicyRefusal does (decision: D3, round 1) (constraint: Its cases decide the four acceptance items and the first two unchanged points) (evidence: cli/internal/claudecode/organization_test.go) (source: request)

## Source comparison
- Addressed: acceptance items 1 and 2, with the key `system/dev_intent`: D1 and the scenario "A round with an unknown system event before init finishes and counts the event".
- Addressed: acceptance item 3, with the key `system/compact_boundary`: D1 and the scenario "A compact_boundary event before init is only counted".
- Addressed: acceptance item 4, with the detail `the first event was "assistant/", not system/init`: D2 and the scenario "Another event type before init still fails the round".
- Addressed: the documented startup events and a stream without init: D2 and the scenario "The documented startup events are not counted and init is still required".
- Addressed: the requested Go test, run in `cli` with `go test -count=1 -v -run TestEventsBeforeInit ./internal/claudecode`: D3 and the Tests section. The scenarios observe the round themselves and do not run this test, because the Build writes it.
- Superseded: the refusal of an unknown system event before init. No earlier Intent expects it.

## Tests
- An unknown system event before init is counted and skipped, and the round finishes: a case of the new TestEventsBeforeInit (regression)
- compact_boundary before init is counted and emits no compaction event: a case of the new TestEventsBeforeInit (regression)
- The documented startup events before init are accepted and not counted: a case of the new TestEventsBeforeInit (unit)
- An assistant event before init, after an ignored event, fails the round with the present detail: a case of the new TestEventsBeforeInit (unit)
- none: no collection scenario, because the change handles one stream event at a time and calls no data store or external service

## Proof size
The small Go driver exists because the round code is internal to its package and no existing step or fixture feeds it event lines. It is laid over the package only while a step runs and asserts nothing itself; the expected values are in the feature.

## Feasibility
- none
