# Fix the CLI model precedence fixture

Slug: release-held-kogen-coordinator
Model: not applicable — static test data correction, no state transitions change
Acceptance:
- .kogen/intents/release-held-kogen-coordinator/acceptance.feature
- features/steps/release-held-kogen-coordinator__models.js
- features/steps/release-held-kogen-coordinator__proof/pass.cjs

Fix only the host-local precedence subtest in cli/readiness/readiness_test.go. Replace the retired valid example and its expected Build login detail and fix provider, not the assertions. Keep production behavior, pins, release automation and held provider removal unchanged. Do not release or repeat remove-opencode-go-cli.

## Decisions
- Use a distinct supported provider such as chatgpt/gpt-6.1-terra for local Build with the existing high effort and supergrok team lineup; local Build wins, team Shape and Review still apply, fixes list both providers once in order, and the invalid provider case still rejects. (evidence: cli/readiness/readiness_test.go; cli/readiness/readiness.go) (source: request)
- Verify on main and compatibility with the new Coordinator using offline fixtures. Run from cli with Go 1.27.2 and cached dependencies, GOWORK, GOPROXY and GOSUMDB off: go test ./readiness -run '^TestModelsChecks$' -count=1 -v on main and again with -mod=mod -modfile pointing to a temporary check.mod paired with check.sum copied from the CLI module files with only the candidate Coordinator substituted and sums added. Require exit zero and verbose PASS for the parent and both named cases in the feature on each run. (evidence: cli/readiness/readiness_test.go) (source: request)

## Source comparison
- Addressed EU2 qualification 20261215T193319Z all.checks.log at cli/readiness/readiness_test.go:297: Offline role precedence records the retired-provider error and runs both 58c78d64fa5a and d18346287944, not a rollback. The fixture assertions and real tests cover the requested replacement, exact ordered diagnostics and unchanged rejection.
- Addressed CLI-only authorization and exclusions in the opening scope; the slug does not authorize release. No omitted, conflicting or superseded requirements.

## Tests
- Supported distinct providers preserve role precedence and ordered unique fixes across both Coordinators: update TestModelsChecks/the_host-local_models_file_wins_per_role (regression)
- Invalid local provider still rejected with file and edit guidance: retain TestModelsChecks/a_refused_models_file_is_a_fail_line_naming_the_file (existing)

## Feasibility
- Main passed and candidate module was cached (probe 1: exit 0, 30.8 s).
- Temporary module reproduced the candidate rejection; two-line scratch substitution passed on both versions (probe 2: exit 0, 22.8 s).
- Generated implementation overlays and extracted runner observer wiring (probes 3 and 4: exit 0, 0.1 s and 0.0 s).
- evidence: {"id":"passes","kind":"observer","inputs":["cli/readiness/readiness_test.go",".kogen/intents/release-held-kogen-coordinator/acceptance.feature"],"observers":["features/steps/release-held-kogen-coordinator__proof/pass.cjs"],"checks":[{"name":"good","command":"cd cli && GOPROXY=off GOWORK=off GOSUMDB=off go test ./readiness -run '^TestModelsChecks$' -count=1 -v | node -e \"const fs=require('fs'),names=fs.readFileSync('../.kogen/intents/release-held-kogen-coordinator/acceptance.feature','utf8').match(/TestModelsChecks[^ |]+/g);process.exit(require('../features/steps/release-held-kogen-coordinator__proof/pass.cjs')({status:0,stdout:fs.readFileSync(0,'utf8')},{precedence:names[0],refused:names[1]})?0:1)\"","exit":0,"output":""},{"name":"bad","command":"cd cli && GOPROXY=off GOWORK=off GOSUMDB=off go test ./readiness -run '^TestModelsChecks$' -count=1 -v -skip 'TestModelsChecks/a_refused' | node -e \"const fs=require('fs'),names=fs.readFileSync('../.kogen/intents/release-held-kogen-coordinator/acceptance.feature','utf8').match(/TestModelsChecks[^ |]+/g);process.exit(require('../features/steps/release-held-kogen-coordinator__proof/pass.cjs')({status:0,stdout:fs.readFileSync(0,'utf8')},{precedence:names[0],refused:names[1]})?0:1)\"","exit":1,"output":""}]}
