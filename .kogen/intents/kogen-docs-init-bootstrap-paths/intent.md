# Document the init repository states

Slug: kogen-docs-init-bootstrap-paths
Model: not applicable — documentation copy only; no state or interacting rules change
Acceptance:
- .kogen/intents/kogen-docs-init-bootstrap-paths/acceptance.feature
- features/steps/kogen-docs-init-bootstrap-paths__copy.js

The user docs explain the three Git repository states `kogen init` handles. `docs/getting-started.md` describes a truly empty Git repository (no commits and no uncommitted files, where `kogen init` writes a configuration-only `Initial commit`), an unborn repository with uncommitted files (refused with `environment/no_commits`, exit 3, until those files are committed) and a repository with an existing commit (where `kogen init` writes a separate `Add Kogen configuration` commit). It no longer implies that a repository with an existing commit is the only supported starting point. `docs/troubleshooting.md` gains a subsection under `## Before a command can run` for the `environment/no_commits` refusal, including the `git add -A && git commit -m "Initial commit"` fix before running `kogen init`. Only documentation changes: no CLI behavior, no comments, no fallbacks, no options. Every check in `.kogen/project.yaml`, including `no-home-paths` and `suite`, must still pass, so the new docs contain no home-directory paths.

## Decisions
- The three repository states are described as separate paragraphs in step 3 ("Initialise the project") of `docs/getting-started.md`, and line 3 drops "with a clean committed tree" so it requires only a Git repository (decision: D1, round 1) (evidence: docs/getting-started.md) (source: request)
- The `environment/no_commits` refusal is documented with the message form the specification gives, `environment/no_commits: <n> file(s) are not committed yet; commit them first (git add -A && git commit -m "Initial commit"), then run kogen init`, exit 3 (decision: D2, round 1) (evidence: spec/prose/01-project-setup.md; cli/consumes/kogen-setup/README.md) (source: request)
- The troubleshooting subsection is titled "Files not committed yet" and is placed under `## Before a command can run`; getting-started links to it (decision: D3, round 1) (evidence: docs/troubleshooting.md) (assumption: the subsection title is chosen here; the request names none) (source: request)
- No AGENTS.md or GEMINI.md files are added (decision: D4, round 1) (source: request)

## Source comparison
- Wanted 1 (three states in `docs/getting-started.md`): addressed by the first three scenarios of `.kogen/intents/kogen-docs-init-bootstrap-paths/acceptance.feature`.
- Wanted 2 (no implication that an existing commit is required): addressed by the fourth scenario, which checks line 3.
- Wanted 3 (`docs/troubleshooting.md` subsection under `## Before a command can run`, exit 3, fix command): addressed by the fifth scenario.
- Wanted 4 (every project check passes): the configured `no-home-paths` and `suite` checks run on the Build; existing docs-reading steps and Go tests are unchanged.
- Not wanted (comments, fallbacks, options, extra scope): nothing beyond the two docs files changes.
- Request references, kept verbatim: the earlier fix `k-docs-init-bootstrap-paths` was dropped in the docs rewrite; the stale text is at `docs/getting-started.md:3,65-95`; the live behavior it must match is in `setup/init.go:219-231,467-471,2905-2913`. These locate the problem and the behavior to document; they are not edited by this Intent.

## Tests
- Getting-started guide documents the empty, unborn and existing-commit repository states: scenarios 1 to 3 in the acceptance feature (scenario)
- Getting-started guide no longer requires an existing commit: scenario 4 in the acceptance feature (scenario)
- Troubleshooting guide documents `environment/no_commits`, exit 3 and the fix under `## Before a command can run`: scenario 5 in the acceptance feature (scenario)
- Every configured check still passes: the existing `no-home-paths` and `suite` checks (existing)

## Feasibility
- none
