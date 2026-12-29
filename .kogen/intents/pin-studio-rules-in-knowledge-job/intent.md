# Pin studio rules in knowledge job

Slug: pin-studio-rules-in-knowledge-job
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### pin-studio-rules-in-knowledge-job
Depends-on: kogen-coordinator/03b4469c-8913-47c5-9dd3-f2f2fa073d46, kogen-review/c4f12925-e98d-4e31-8f17-dff89966455a, kogen-build/81db0764-c5bd-4281-80e7-40b38ad2e1a7, kogen-shaping/210c1455-bc49-4bcc-9abf-c884f96458d9

### Problem

Plain `kogen` with `KOGEN_KNOWLEDGE_JOB` (`cli/knowledge.go`) cannot pass a repository name to `knowledge.Prepare`, so Studio rules (`studio_workflow` `rules`) do not reach plain-Kogen Shape, Refine, Build, Review, or Build resume runs. Nor does `cli/` have an offline end-to-end test proving pinned Studio rules stay fixed across all six continuation boundaries while `.kogen/studio-rules.yaml` is ignored.

### Need

Wire optional `repo` into `KOGEN_KNOWLEDGE_JOB`, document it, and verify all six boundaries offline in `cli/`:

- In `cli/knowledge.go`:
  - Add `Repo string` (`json:"repo"`) to `knowledgeJob`.
  - In `prepareKnowledge`, when `in.Repo != ""`, require `validKnowledgeID(in.Repo)` and non-empty `in.Workspace`, `in.Product`, and `in.Server`, returning `"invalid knowledge job or checkout"` before touching Studio or writing files (matching `in.QueueItem`). Existing `in.Product != ""` checks already require `KOGEN_STUDIO_TOKEN_FILE`.
  - Pass `Repo: in.Repo` into `knowledge.Request`. Keep `in.Repo == ""` jobs unchanged.
- In `docs/configuration.md` under `## Dispatcher-provided product knowledge (experimental)`:
  - Add a bullet documenting optional `repo` (with `server`, `workspace`, `product`, and `KOGEN_STUDIO_TOKEN_FILE`) to pin Studio rules (workspace, product, and repository rules) at Shape intake across pending answers, Refine (`--revise`), Approve, Build, Review, and Build resume, while fresh attempts fetch the latest rules and `.kogen/studio-rules.yaml` is unused.
- Add unit tests in `cli/knowledge_test.go`:
  - `TestKnowledgeRepoValidation`: invalid `repo` values (`.`, `..`, `../escape`, `a/b`, `/escape`, `a\b`, spaces, tabs, control runes) and missing `workspace`, `product`, `server`, or `KOGEN_STUDIO_TOKEN_FILE` fail before any Studio call and leave no knowledge files or `.receipt`.
  - `TestKnowledgeRepoDispatch`: intake pins `r1`; after Studio flips `r1` to `r2`, pending answers, Approve, Build, and Resume make zero `studio_workflow` `rules` calls and keep `r1`; tampering/deleting a phase file or manifest, or changing `repo` in the job file, fails closed.
- Add an offline model-free CLI test (`TestKnowledgeStudioRules`) in `cli/knowledge_studio_rules_test.go` (using `sharedCLI(t)`, symlink-resolved temp checkout with inherited `KOGEN_*` vars stripped, a fake Responses provider recording all request bodies, a fake Studio MCP server serving `studio_products show` and flip-able `studio_workflow` `rules` `r1` to `r2`, and a loopback HTTP 403 server in a stale `.kogen/studio-rules.yaml`) replaying all six boundaries without Factory:
  1. Model Shape on `r1` asks a question (`exit 5`), then Studio flips `r1` to `r2`: pending answers, Refine (`--revise`), Approve (0 model calls), first Build, independent Review (interrupted on its first request with HTTP 503 and `Retry-After: 61` so Build exits 4 checkpointed at review with zero retry sleep), and `kogen intent resume <id>` succeed; every role conversation request (initial Shape, pending-answer Shape, Refine, Builder, first Review, resumed Review) delivers `r1` once, no recorded model request (including Shape's auxiliary checkers) ever delivers `r2`, zero `studio_workflow` `rules` calls occur after Shape intake, zero requests hit the stale `.kogen/studio-rules.yaml` server, and no `.kogen/local/studio-rules` directory is created.
  2. Prose request-as-Intent Shape on `r1`, then flipping `r1` to `r2`, then `--revise`, Approve, Build, and Review delivers `r1` (never `r2`) to Build and Review with zero `studio_workflow` `rules` calls after Shape intake and zero `/api/rules` hits.
  3. A fresh attempt (new job ID in a fresh checkout, using model Shape) fetches `studio_workflow` `rules` once and delivers `r2` across Shape, Build, and Review.
  4. Deleting or altering `shape.md`, `build.md`, `review.md`, or `manifest.json` (after making the `0400` file writable), or changing `repo` in the job file before pending answers, Refine, Build, or Resume exits 3 before any model call and leaves approval and tracked files intact.

Unchanged: standalone `kogen` without `KOGEN_KNOWLEDGE_JOB`, existing decision/asset/queue-item/Canon jobs, and all other commands. Earlier Intents are history; `go test -race ./...` in `cli/` and `sh test/suite.sh` stay green.

### Acceptance

Each fails on main and passes after, run from the repository root.

1. `cli/knowledge.go` wires `Repo` and `docs/configuration.md` documents it: `grep -qF 'json:"repo"' cli/knowledge.go && grep -qE 'Repo:[[:space:]]+in\.Repo' cli/knowledge.go && grep -qF 'Studio rules' docs/configuration.md`
2. All three new tests exist and pass under `-race`: `grep -qE '^func TestKnowledgeRepoValidation\(' cli/knowledge_test.go && grep -qE '^func TestKnowledgeRepoDispatch\(' cli/knowledge_test.go && grep -qE '^func TestKnowledgeStudioRules\(' cli/knowledge_studio_rules_test.go && (cd cli && go test -race -count=1 -run 'TestKnowledgeRepo|TestKnowledgeStudioRules' ./)`
3. `TestKnowledgeStudioRules` proves that after Studio flips `r1` to `r2` mid-attempt, every role conversation across pending answers, Refine (`--revise`), prose request-as-Intent `--revise`/Build/Review, first Build, independent Review, and `kogen intent resume` receives `r1` (no model call ever sees `r2`, zero post-intake `studio_workflow` `rules` calls, zero `/api/rules` hits), a fresh attempt receives `r2`, and tampered/deleted/scope-swapped snapshots exit 3 before any model call.


Landed prerequisites:
kogen-coordinator/03b4469c-8913-47c5-9dd3-f2f2fa073d46 4fed02c078c3f599ebe136a00d0574e58b29f070
kogen-review/c4f12925-e98d-4e31-8f17-dff89966455a cc46c21fc063b89f53107cfaab885a432aee97ba
kogen-build/81db0764-c5bd-4281-80e7-40b38ad2e1a7 8ce48296f4d60618309a96873613b68991bcaca0
kogen-shaping/210c1455-bc49-4bcc-9abf-c884f96458d9 a80cb214dd752f993b40149e9b758cac450677b5
