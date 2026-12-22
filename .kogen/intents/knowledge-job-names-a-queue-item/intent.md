# Add queue_item to knowledge job

Slug: knowledge-job-names-a-queue-item
Model: not applicable — adds one optional field and its validation to the knowledge job schema and forwards it to the pinned coordinator; no new state machine or lifecycle transitions
Acceptance:
- .kogen/intents/knowledge-job-names-a-queue-item/acceptance.feature
- features/steps/knowledge-job-names-a-queue-item__steps.js
- features/steps/knowledge-job-names-a-queue-item__driver/observe_test.go

Extend `knowledgeJob` and `prepareKnowledge(ctx, job, path, tokenPath)` in `cli/knowledge.go` to accept an optional `queue_item` string identifying a Studio queue item. Validate a non-empty `queue_item` with the same rules as `id` (a single local path component, no path separators, no spaces or control characters), refusing invalid values with `invalid knowledge job or checkout` before contacting Studio or writing files. Require `workspace`, `product`, `server` and the owner-only token file when `queue_item` is set, and forward `QueueItem` to `knowledge.Request` in the pinned `kogen-coordinator` module so it prepares screens, cited sources and brand files without requiring `decisions` or `assets` pins. Preserve jobs without `queue_item`, refusal of unknown job fields, stripping of `KOGEN_KNOWLEDGE_JOB` and `KOGEN_STUDIO_TOKEN_FILE` before project commands, the existing receipt, digest, resume and approval-binding behavior, and all scenarios of `kogen-knowledge-validate-job-id-and-digest` and `kogen-knowledge-receipt-reject-unknown-fields`. Update `docs/configuration.md` to list `queue_item` in the dispatcher knowledge job description. (evidence: cli/knowledge.go; cli/knowledge_test.go; cli/engine.go; cli/go.mod; docs/configuration.md)

## Decisions
- Add optional queue_item to knowledgeJob in cli/knowledge.go, validate it with the same single local path component and no whitespace or control character rules as id, require product when queue_item is set, and forward it to knowledge.Request.QueueItem (decision: D1, round 1) (constraint: Reject invalid queue_item with invalid knowledge job or checkout before contacting Studio or writing files) (constraint: Keep DisallowUnknownFields on knowledgeJob so unknown fields remain refused) (constraint: Require workspace, product, server and the owner-only token file when queue_item is set) (evidence: cli/knowledge.go; cli/go.mod) (source: request)
- Keep the existing receipt, digest, resume, approval-binding and environment-variable stripping behavior unchanged for jobs with or without queue_item (decision: D2, round 1) (constraint: Send nothing to Studio except the configured reads) (constraint: Keep KOGEN_KNOWLEDGE_JOB and KOGEN_STUDIO_TOKEN_FILE unset before project commands and executors) (evidence: cli/knowledge.go; cli/engine.go; cli/knowledge_test.go) (source: request)
- Document optional queue_item in the dispatcher knowledge job fields list of docs/configuration.md (decision: D3, round 1) (evidence: docs/configuration.md) (source: request)

## Source comparison
- Addressed: Acceptance 1 maps to D1 and the Shape queue-item scenario using a local `net/http/httptest` stand-in server answering the handoff and asset reads.
- Addressed: Acceptance 2 and the `id`-equivalent validation rule map to D1 and the invalid `queue_item` scenario asserting the invalid-ID error and no written files.
- Addressed: Acceptance 3 and the Studio settings requirement map to D1 and the missing-product refusal scenario.
- Addressed: Acceptance 4 and the unchanged receipt, digest, resume and approval-binding behavior map to D2 and the Build approval-and-tamper scenario.
- Addressed: Acceptance 5 and the unchanged-behavior clauses map to D1, D2 and the job-without-`queue_item` and unknown-field scenario; the scenarios of `kogen-knowledge-validate-job-id-and-digest` and `kogen-knowledge-receipt-reject-unknown-fields` remain untouched and true.
- Addressed: The documentation requirement maps to D3 and the `docs/configuration.md` scenario. The pinned `kogen-coordinator` in `cli/go.mod` already includes the prerequisite `QueueItem` field, so no protected manifest edits are needed. (evidence: cli/go.mod; cli/knowledge.go; docs/configuration.md)

## Tests
- Accept valid `queue_item` in Shape and materialize cited files from Studio: add focused `prepareKnowledge` integration coverage in `cli/knowledge_test.go` using a local `net/http/httptest` stand-in server (integration)
- Reject invalid `queue_item` identifiers without writing files: add focused `prepareKnowledge` cases in `cli/knowledge_test.go` for non-local, separator, whitespace and control-character values (unit)
- Reject `queue_item` when `product` is missing: add focused `prepareKnowledge` cases in `cli/knowledge_test.go` with and without `canon` enabled (unit)
- Verify approved `queue_item` knowledge on Build and refuse changed stand-in bytes: add focused `prepareKnowledge` integration coverage in `cli/knowledge_test.go` across Shape, Approve and Build (integration)
- Preserve jobs without `queue_item`, unknown-field refusal and existing job/receipt checks: retain `TestKnowledgeDispatch` and `TestKnowledgeDispatchValidation` in `cli/knowledge_test.go` and add an unknown-field job refusal case (existing)
- Document `queue_item` in the dispatcher knowledge job description: verify `docs/configuration.md` lists `queue_item` under the dispatcher knowledge section (scenario)

## Proof size
`prepareKnowledge` is an unexported function in package `main` (`cli/knowledge.go`), and the request specifies calling `prepareKnowledge` directly with a local `net/http/httptest` stand-in server. No existing step file can observe this without reusing another Intent's steps, so `features/steps/knowledge-job-names-a-queue-item__driver/observe_test.go` provides a single minimal Go test overlay driver exercised by `features/steps/knowledge-job-names-a-queue-item__steps.js`.

## Feasibility
- evidence: {"id":"knowledge-queue-item-observer","kind":"observer","inputs":["features/steps/knowledge-job-names-a-queue-item__steps.js","features/steps/knowledge-job-names-a-queue-item__driver/observe_test.go"],"observers":["features/steps/knowledge-job-names-a-queue-item__steps.js","features/steps/knowledge-job-names-a-queue-item__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/knowledge-job-names-a-queue-item__steps.js good","exit":0,"output":"Observed baseline knowledge job acceptance, unknown-field refusal, and invalid-input refusals\n"},{"name":"bad","command":"node features/steps/knowledge-job-names-a-queue-item__steps.js bad","exit":1,"output":"Rejected false success expectation for an unknown job field\n"}]}
