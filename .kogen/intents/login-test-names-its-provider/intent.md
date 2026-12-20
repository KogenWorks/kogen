# Name chatgpt in the ChatGPT login consumer test

Slug: login-test-names-its-provider
Model: not applicable — updating one test's RequireLogin role argument to name chatgpt has no state machine or interacting state transitions
Acceptance:
- .kogen/intents/login-test-names-its-provider/acceptance.feature
- features/steps/login-test-names-its-provider__steps.js

Update the final `provider.RequireLogin` call in `TestLoginSignsInToChatGPTThroughTheRedirectFunc` in `cli/consumes/kogen-loop/provider_login_test.go` so it asks `RequireLogin` about `chatgpt` (`[]provider.Role{{Provider: "chatgpt"}}`) instead of a role with no provider name (`[]provider.Role{{}}`), and ensure no Go test file under `cli/consumes/kogen-loop` calls `RequireLogin` with a role that has no provider name.

Keep unchanged: every other test, all production code, comments, options, `cli/third_party/kogen-loop`, `cli/loop-pin.json`, `cli/go.mod` and `cli/go.sum`. Whether the suite passes with the next Loop release is checked outside the Build.

## Decisions
- Pass Provider "chatgpt" in the RequireLogin call at the end of TestLoginSignsInToChatGPTThroughTheRedirectFunc (decision: D1, round 1) (constraint: TestLoginSignsInToChatGPTThroughTheRedirectFunc passes with the bundled Loop and calls provider.RequireLogin naming chatgpt) (constraint: Keep all other tests, production code, comments, cli/third_party/kogen-loop, cli/loop-pin.json, cli/go.mod and cli/go.sum unchanged) (evidence: cli/consumes/kogen-loop/provider_login_test.go) (source: request)
- Ensure no Go test file under cli/consumes/kogen-loop passes RequireLogin a role without a provider name (decision: D2, round 1) (constraint: Every RequireLogin call in cli/consumes/kogen-loop/*_test.go that passes a role names its provider) (evidence: cli/consumes/kogen-loop/provider_login_test.go; cli/consumes/kogen-loop/provider_catalog_test.go) (source: request)

## Source comparison
- Request Need 1 (`TestLoginSignsInToChatGPTThroughTheRedirectFunc`'s last check asks `RequireLogin` about `chatgpt`, checks something real and gives the same result with the bundled Loop and the new one): addressed in D1, `cli/consumes/kogen-loop/provider_login_test.go`, and acceptance scenario 1.
- Request Need 2 (no test under `cli/consumes/kogen-loop` passes `RequireLogin` a role without a provider name): addressed in D2 and acceptance scenario 2.
- Request Keep unchanged / Not wanted (every other test, all production code, comments, options, `cli/third_party/kogen-loop`, `cli/loop-pin.json`, `cli/go.mod`, `cli/go.sum` untouched; rehearsal with the next Loop stays outside the Build): preserved in prose and D1.

## Tests
- `TestLoginSignsInToChatGPTThroughTheRedirectFunc` checks `RequireLogin` for `chatgpt` and passes with the bundled Loop: update `TestLoginSignsInToChatGPTThroughTheRedirectFunc` in `cli/consumes/kogen-loop/provider_login_test.go` and run acceptance scenario 1 (integration)
- No Go test file under `cli/consumes/kogen-loop` passes `RequireLogin` a role without a provider name: run acceptance scenario 2 (regression)

## Feasibility
- none
