# Reject malformed knowledge receipts

Slug: kogen-knowledge-receipt-reject-unknown-fields
Model: not applicable — this changes validation of one persisted JSON object, not lifecycle transitions
Acceptance:
- .kogen/intents/kogen-knowledge-receipt-reject-unknown-fields/acceptance.feature
- features/steps/kogen-knowledge-receipt-reject-unknown-fields__steps.js
- features/steps/kogen-knowledge-receipt-reject-unknown-fields__driver/observe_test.go

`prepareKnowledge(ctx, job, path, tokenPath)` in `cli/knowledge.go` currently uses permissive `json.Unmarshal` on `path + ".receipt"`. Replace that receipt decode with `DisallowUnknownFields()` and require EOF after the single receipt object, allowing trailing JSON whitespace. An unknown field or trailing tokens return a nil completion function and the exact error `knowledge receipt does not match the dispatch`. Keep the existing dispatch, digest, task and approval checks. Receipts written by `knowledgeReceipt.save` still succeed on approve, build and resume when the existing dispatch, approval and checkpoint prerequisites for the command are met. (evidence: cli/knowledge.go; cli/knowledge_test.go; cli/engine.go)

## Decisions
- [all repositories] Reusable modules come before extracting a library. (source: request)
- [all repositories] No AGENTS.md or GEMINI.md files. (source: request)
- [kogen] No hard limits on time, size or tries: only soft targets. (source: request)
- No comments, no fallbacks, no options, nothing beyond the outcomes above. (source: request)
- Keep the receipt format and the shared knowledge preparation entry point for resume, approve and build. (decision: D1, round 1) (evidence: cli/knowledge.go; cli/knowledge_test.go; cli/engine.go) (source: request)

## Source comparison
- Addressed: Wanted 1 maps to the strict decoding and exact error above and both rejection scenarios in `acceptance.feature`. The unknown-field scenario preserves the reported `"extra":"unexpected"` member. The historical `TestReproKnowledgeReceiptValidation` failure on `88d39f6` describes the bug; it is not a test dependency. The trailing-object scenario guards the existing rejection against regression when replacing `json.Unmarshal`.
- Addressed: Wanted 2 maps to the three saved-receipt scenarios, with matching approval and checkpoint fixtures where required. Wanted 3 maps to focused tests in `cli/knowledge_test.go` under Tests; the protected acceptance observer calls the same production entry point with real local receipt files and does not rely on new Build tests.
- Addressed: The request's Decisions and Not wanted constrain the scope above. No other behavior, settings, dependencies, protected paths or configured checks change. The permissive receipt decode is the only superseded behavior; the job decoder and the existing knowledge lifecycle remain in place. No requested outcome is omitted or conflicts with the contract. (evidence: cli/knowledge.go; cli/knowledge_test.go; .kogen/project.yaml)

## Tests
- Reject unknown receipt fields: add focused coverage in `cli/knowledge_test.go` to reproduce silent acceptance and assert the exact dispatch mismatch error (regression)
- Reject trailing JSON tokens: add focused coverage in `cli/knowledge_test.go` asserting the same error when a second JSON value follows the receipt (unit)
- Accept a matching saved receipt: retain or extend the successful saved-receipt cases in `TestKnowledgeDispatch` in `cli/knowledge_test.go` for approve, build and resume (existing)
- Exercise validation against persisted receipts through `prepareKnowledge`: run all five cases using real owner-only local files and a canonical-only dispatch fixture (integration)

## Feasibility
- The checked-in `TestKnowledgeDispatch` passed using Go 1.27.2 and Git 2.53.0; an offline `go test -count=1 -json -run '^TestKnowledgeDispatch$' .` from `cli/` ran and passed that exact named test. Acceptance uses the configured Node/Cucumber runner, the same offline Go toolchain and a temporary Go test overlay; the canonical guidance fixture needs only a local shell, no token or service. The observer Go file was gofmt-clean and the Node file passed `node --check`.
- evidence: {"id":"receipt-observer","kind":"observer","inputs":["features/steps/kogen-knowledge-receipt-reject-unknown-fields__steps.js","features/steps/kogen-knowledge-receipt-reject-unknown-fields__driver/observe_test.go"],"observers":["features/steps/kogen-knowledge-receipt-reject-unknown-fields__steps.js","features/steps/kogen-knowledge-receipt-reject-unknown-fields__driver/observe_test.go"],"checks":[{"name":"good","command":"node features/steps/kogen-knowledge-receipt-reject-unknown-fields__steps.js good","exit":0,"output":"Saved receipts and trailing JSON produced the expected outcomes\n"},{"name":"bad","command":"node features/steps/kogen-knowledge-receipt-reject-unknown-fields__steps.js bad","exit":1,"output":"Detected that the receipt with trailing JSON did not succeed\n"}]}
