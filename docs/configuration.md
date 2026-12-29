# Configuration

Kogen reads two committed files and one optional host-local file. `kogen init` writes and commits the first two.

## `.kogen/project.yaml`

The project's commands. Init finds them, runs each once on the committed tree and keeps the ones that pass. Edit it where you disagree, then commit it.

```yaml
version: 1
commands:
  setup:                      # run before each Build and verification pass, in order
    - 'go mod download'
  fix:                        # fixers, run once after each builder round
    - 'gofmt -w .'
  checks:                     # a Build commits only when all of these pass
    - {name: format, run: 'test -z "$(gofmt -l .)"'}
    - {name: tests, run: 'go test ./...'}
  acceptance:
    run: 'NODE_PATH="$KOGEN_CUCUMBER" "$KOGEN_NODE" "$KOGEN_CUCUMBER/@cucumber/cucumber/bin/cucumber.js"
      --strict --require ''features/steps/*.js''
      --format "message:$KOGEN_ACCEPTANCE_REPORT" "$KOGEN_ACCEPTANCE_FEATURES"'
    steps_dir: 'features/steps'  # where shaping writes step files
protect: ['.golangci.yml']    # check settings a Build must not change
```

- `version`: always `1`.
- `commands.setup`: shell commands that prepare the tree, such as installing dependencies.
- `commands.fix`: deterministic fixers, such as a formatter.
- `commands.checks`: `{name, run}` pairs; names are unique, lowercase, with letters, digits and dashes; `acceptance` and `model` are reserved.
- `commands.acceptance.run`: the Cucumber command; Kogen sets `KOGEN_NODE`, `KOGEN_CUCUMBER`, `KOGEN_ACCEPTANCE_FEATURES` and `KOGEN_ACCEPTANCE_REPORT`.
- `commands.acceptance.steps_dir`: the folder for step files; they use `require('@cucumber/cucumber')`.
- `protect`: paths or globs of linter, formatter and similar settings; they are part of every approved baseline.

Commands run with `/bin/sh -c` in the repository root and have no time limit.
A check that already fails on the unchanged tree does not stop a Build from starting, but the Build lands only when every check passes.
For a test that fails now and then, rerun the failed tests in the same check, for example `npm test || npm test`.
Start services such as databases yourself, and put what prepares them in `setup`.
An invalid file is refused as `environment/project_config_invalid` with one `line <n>: <message>` per problem.

### The command environment of a Build

`kogen intent build`, `kogen intent resume` and `kogen intent resume-corrected` use the inherited environment for configured setup, fixers, checks and the builder's shell tool, with two fixed color rules:

- `FORCE_COLOR` is removed (setting it to `0` would trigger Node's conflict warning with `NO_COLOR`).
- `NO_COLOR` is set to `1`.

All other inherited entries, including `PATH`, pass through unchanged. Kogen leaves `NPM_CONFIG_PROGRESS` and `npm_config_progress` to the caller: each spelling keeps its inherited value, or stays absent if the caller did not set it. An assignment inside a command (for example `FORCE_COLOR=2 cmd` or `npm_config_progress=false npm test`) still takes precedence.

### Updating dependencies when files are protected

Dependency-only manifests and lockfiles can change in a Build while preserving checks and actual verification configuration. For example, `go.mod` and `go.sum` are ordinary dependency inputs; being consumed by a check is not grounds for protection. Do not add or remove paths from `protect` wholesale on that basis.

If a combined manifest is explicitly protected, the whole file cannot change in an ordinary Build: there is no dependency-only exception, and approval of an Intent does not grant protected-file edit permission.

For example, `mix.exs` can contain dependencies and the `test` alias reached by configured `mix test`. Likewise, `package.json` can contain dependencies and the `test` script reached by configured `npm test`. Whole-file protection applies to either only when it is explicitly protected, not because of its name or language.

After `shape/protected_conflict`, the CLI names the files to review. First revise the request to avoid the protected edit if possible. Otherwise, outside Build:

1. Review the exact dependency and lockfile diff against the current base, keeping existing test definitions protected.
2. Apply the candidate change to a fresh checkout and verify all existing checks and any proposed new checks.
3. For a new required check, review its command and actual check configuration in that baseline change and verify it before enabling it.
4. Commit the reviewed change, then shape again on the updated base with `kogen intent shape <slug> request.md`.

A Shape refusal starts no Build and does not need recovery. For a Build stopped by a protected-file contradiction, follow the separate [Build recovery instructions](getting-started.md#6-build).

## `.kogen/models.yaml`

The team lineup: which model runs each role. A role the file omits keeps its default.

```yaml
models:
  shape:  {provider: chatgpt, model: gpt-6.1-sol, effort: high}
  build:  {provider: anthropic, model: claude-sonnet-5-5, effort: medium}
  review: {executor: claude-code, model: claude-opus-5-5, effort: high}
```

- `shape`: the role for Shape and Refine.
- `build`: the role that implements the Intent.
- `review`: the independent reviewer; it starts its own conversation.
- `provider`: `chatgpt`, `supergrok`, `anthropic`, `openai-compatible` or `messages-compatible` (experimental); omitted means `chatgpt`. `claude-code` is an `executor`, not a `provider`; [providers.md](providers.md) compares them all.
- `executor`: `native` (the default) or an external executor. Omit `provider` and `base_url` for external roles. Use `claude-code` for Kogen's pinned Claude Code. For experimental Antigravity support, install and sign in to `agy` on the host and set any of Shape, Build or Review to `{executor: antigravity, model: gemini-4-neon, effort: high}`. Kogen checks that the command exists. Authentication and model availability are checked by agy at runtime. Feedback uses the same conversation within a live session. Pending Shape questions can also continue across CLI invocations with the original saved Antigravity conversation. Use the same checkout, slug, model, guidance and executor version. Supply the numbered answers to Shape. A missing conversation or uncertain previous send stops the command. This does not enable general Build restart recovery.
- `model`: any nonempty name; Kogen sends it unchanged.
- `effort`: any nonempty value; for `anthropic` and `claude-code` it is `low`, `medium`, `high`, `xhigh` or `max`.
- `base_url`: the host of an `openai-compatible` or `messages-compatible` role.

`messages-compatible` is the experimental streamed Messages route: opt-in through `kogen provider login messages-compatible`, never a default lineup or a `kogen init` choice, and no role on it is qualified.
Its login is a credential of its own, separate from `openai-compatible` and `anthropic`; a role without a saved login fails naming `kogen provider login messages-compatible`.
The host in this example is a configurable placeholder, not a verified endpoint:

```yaml
models:
  build: {provider: messages-compatible, base_url: https://messages.example.com, model: your-model, effort: high}
```

Defaults are `gpt-6.1-sol` at `high` for shape, `gpt-6.1-sol` at `medium` for build and `gpt-6.1-terra` at `medium` for review.
The default review model has no qualification record; the verified Review is gpt-6.1-sol at high or claude-sonnet-5-5 at medium.
When Claude Code is your only login, init writes the `claude-code` executor for all three roles.
Each role needs its provider's login only when the role runs; see `kogen provider login` in [getting-started.md](getting-started.md).
Changing a role changes the approval baseline: approve the Intent again before the next Build.
A bad role or effort is refused as `environment/project_config_invalid`, naming the file and line.

## `.kogen/local/models.yaml`

An optional override in the same form, for one machine. Git ignores `.kogen/local/`, so it is never committed.

```yaml
models:
  build: {provider: anthropic, model: claude-sonnet-5-5, effort: high}
```

Precedence is the defaults, then `.kogen/models.yaml`, then `.kogen/local/models.yaml`.
A role in the local file replaces the whole role: here `shape` and `review` stay as the team file says.

## Where the rest is

Provider details, executor behaviour, prompt caching and ready lineups are in `spec/reference/` of the Kogen repository.
## Dispatcher-provided product knowledge (experimental)

An authorized dispatcher can supply accepted Studio decisions, approved artwork
and local Canon guidance. Ordinary standalone commands need no additional files.

Use a dedicated checkout with `/.kogen/local/` ignored and untracked. For each
new Shape request create a private JSON file outside the checkout. Set
`KOGEN_KNOWLEDGE_JOB` to its absolute path. For Studio jobs also set
`KOGEN_STUDIO_TOKEN_FILE` to an absolute path to a separate private file
outside the checkout. Both files must be readable only by their owner. Kogen
removes these two variables before invoking project commands and executors.

The dispatcher generates the following fields.

- `root` is the real checkout path, `slug` the Intent slug, and `id` a new
  unique run identifier.
- For Studio, supply the trusted `server`, `workspace`, `product` and
  `decisions` as an array of exact accepted `id` and `revision` pairs.
  Include the applicable approvals and permissions for the intended use.
- For a Studio queue item, supply optional `queue_item` alongside `server`,
  `workspace`, `product` and the owner-only token file; `decisions` and
  `assets` pins are not required.
- For Studio rules, supply optional `repo` alongside `server`, `workspace`,
  `product` and `KOGEN_STUDIO_TOKEN_FILE` to pin workspace, product, and
  repository Studio rules at Shape intake across pending answers, Refine
  (`--revise`), Approve, Build, Review, and Build resume. Fresh attempts fetch
  the latest rules, and `.kogen/studio-rules.yaml` is unused.
- For artwork, supply `assets` with the exact source, digest and approving
  revision. See the [Coordinator requirements](https://github.com/KogenWorks/kogen-coordinator/blob/fe1e68a4da54d7a6b0963ea0217260b529f08e38/knowledge/README.md).
  An empty array delivers no artwork. For a selected lockup referenced
  through a Studio identity guide, include the exact guide ID and revision
  as the asset's `identity` pin. The accepted decision and selected asset
  must cite the same Figma node. The guide must link the asset revision.
- Set `canon` to true to run `kogen-canon` from the host PATH. A Canon-only
  job omits Studio fields.

Keep the job and adjacent `.receipt` private and unchanged through answers,
approval, Build and resume. The receipt contains request text. Each role
reads its own brief in `.kogen/local/knowledge/`. The manifest and original
asset bytes live under `.kogen/local/knowledge-snapshots/knowledge-<id>/`. Stay in the same
checkout. Restore access for a transient read error. For a changed decision
or altered snapshot start a new job in a fresh checkout and approve again.
The command refuses a changed receipt or mismatched approval. The dispatcher
must verify the product and select the intended inputs before invoking Kogen.
