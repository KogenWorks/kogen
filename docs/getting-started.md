# Getting started

From nothing installed to your first landed Build. You need Git, a Git repository, and a model route you can sign in to.
Outputs below come from release v0.1.0-dev.62015185; `<slug>`, `<path>` and `<home>` stand for your own values.

## 1. Install

```sh
curl -fsSL https://get.kogen.dev | sh
```

The installer verifies the release checksum and installs into `~/.local` without administrator rights.
If `~/.local/bin` is not on `PATH`, add the "Add to PATH" line it prints to your shell configuration.
With Homebrew: `brew trust kogenworks/tap && brew install kogenworks/tap/kogen`.

```sh
kogen version
```

```
kogen v0.1.0-dev.62015185 (2026-11-07)
```

`kogen version` prints `kogen v0.1.0-dev.<sha> (<date>)`.

## 2. Sign in

Which account do you want to use?

1. ChatGPT
2. Claude subscription
3. Anthropic API key
4. SuperGrok
5. Advanced setup

On an interactive terminal, `kogen provider login` with no provider asks this same question and takes the number or the name of a choice. Each choice runs its login and saves it privately under `~/.kogen`.
Advanced setup is a custom endpoint: Chat Completions, a base URL and a key.
Scripts and agents name the provider instead; each command saves the login privately under `~/.kogen`:

```sh
kogen provider login chatgpt                                          # browser, on the same machine
printf '%s' "$ANTHROPIC_API_KEY" | kogen provider login anthropic     # no browser: an Anthropic API key on stdin
kogen provider login claude-code                                      # interactive terminal: Kogen's own Claude Code signs in
printf '%s' "$CLAUDE_CODE_OAUTH_TOKEN" | kogen provider login claude-code   # piped: stores the token you already have
```

On an interactive terminal, `kogen provider login claude-code` installs Kogen's pinned Claude Code runtime under `~/.kogen/claude-code/` when it is missing, opens its browser sign-in and saves the subscription token privately.
Piped input is storage only: the token is saved, and no runtime is installed and no sign-in runs.
If the install or sign-in fails, a saved login stays unchanged; run `kogen provider login claude-code` again.
`kogen init` never downloads the runtime.
`kogen init` needs one signed-in route; no ChatGPT login is required when another route, for example an Anthropic key, is available.
List what is saved, without network access:

```sh
kogen provider list
```

```
claude-code: token saved (not verified)
claude-code runtime: Claude Code 2.1.312 installed (<home>/.kogen/claude-code/2.1.312/claude)
```
A fresh home has no `claude-code` row.
## 3. Initialise the project

```sh
kogen init
```

To use an existing Antigravity sign-in, put `agy` on PATH and run `KOGEN_INIT_ROUTE=antigravity kogen init`. This selects Gemini 4 Neon for discovery and any new lineup. Shape and Review use high effort. Build uses medium. Installing `agy` alone leaves the default selection unchanged. If the command fails, Init stops without switching providers.

Init finds how the project builds and tests, keeps the checks that pass on your committed tree, adds Cucumber acceptance and commits `.kogen/project.yaml` and `.kogen/models.yaml`.

In a truly empty Git repository with no commits and no uncommitted files, `kogen init` writes a configuration-only `Initial commit`.

In an unborn repository with uncommitted files, `kogen init` refuses with `environment/no_commits` and exit 3 until those files are committed. See [Files not committed yet](troubleshooting.md#files-not-committed-yet) for the fix.

In a repository with an existing commit, `kogen init` writes a separate `Add Kogen configuration` commit.

Init also adds a Git `pre-commit` hook that keeps `.kogen/intents/` out of your commits: `git add -A && git commit` commits your code and leaves the Intent files in the checkout. Run `kogen init` again in a project initialized earlier, or in a new clone, to add the hook. Init never replaces an existing `pre-commit` hook and adds none when `core.hooksPath` is set; it prints the line to add to your own hook instead. To commit an Intent file on purpose, use `git commit --no-verify`.

`kogen intent build` adds `/.kogen/models/` to the clone's `.git/info/exclude`, so a Build commits no new working model from `.kogen/models/`. The files stay on disk. Commit a model that belongs to the change in `spec/quint/`. Files under `.kogen/models/` that Git already tracks stay tracked, and Git still commits edits to them.

```
Initialized Kogen in <path>
Setup: none
Fix: none
Checks: tests
Protect: none
Acceptance: Cucumber bridge added in features/steps
Commit: 1eb6a4ca Add Kogen configuration
ok install - kogen v0.1.0-dev.62015185 (2026-11-07); node, cucumber and quint run
ok git - repository <path>
ok config - .kogen/project.yaml is valid
ok models - shape, build, review ready
```

The `ok` lines are the readiness report; a failing line is followed by one `  fix:` line.
Next, run `kogen intent shape <slug> <request-file>`.

Without a login, init stops with this error. Sign in by the browser (`kogen provider login chatgpt`) or, with no browser, by an Anthropic key on stdin, then run init again:

```
provider/login: not signed in; run kogen provider login for a supported provider
```

## 4. Shape

Write the request in a file outside the repository (a Build needs a clean working tree), then shape it under a slug:

```sh
kogen intent shape <slug> request.md
```

```
Intent: <path>/.kogen/intents/<slug>/intent.md
Acceptance test: <path>/.kogen/intents/<slug>/acceptance.feature
Step files: features/steps/<slug>__calc.js (new)
Model: not applicable - <reason>
Scenarios: 5 (4 fail now, 1 pass now)
Next: kogen intent approve <slug>
```

With native or Antigravity Shape, if the model needs a decision, it prints numbered questions; answer with `printf '1: a\n' | kogen intent shape <slug> -`. An external `executor: claude-code` cannot resume numbered-answer custody: Kogen preserves the checkpoint and returns `shape/question_custody_external_unresumable`. Use native Shape to continue that checkpoint.
To revise a ready Intent, copy the full SHA-256 from its review card and run `kogen intent shape <slug> <correction-file> --revise <sha256>`. Pending questions must be answered first. A changed revision needs a fresh exact approval.

When a change needs to edit a protected file (dependency manifest, tool-generated lockfile, project or lineup configuration, check script, or earlier Intent file), Shape declares `This change edits protected file <exact repository-relative path>: <reason>.` in `intent.md`. If a request asks to weaken or bypass checks, touch a forbidden custody path, or edit a path the request forbids, Shape refuses with `shape/protected_conflict`. See [Editing protected files](configuration.md#editing-protected-files).

### Writing a request

Write one problem per request, in three parts:

- **Problem**: what is wrong or missing today.
- **Need**: what must change, including what stays unchanged.
- **Acceptance**: numbered checks that fail today and pass once the need is met.

Check it for contradictions before shaping:

```sh
kogen intent check-request request.md
```

### Landing a change you have already proven

If a change is already proven against your current `HEAD`, put it in the checkout as one patch file (written by `git diff --binary` or `git format-patch`) and name it in the request. Shape writes the Intent with no model, and Build applies exactly that patch, runs your checks and Review, and lands it. No builder model runs, and no branch is created or pushed.

Write the patch from your change, then restore the checkout to `HEAD` (keeping the patch file):

```sh
git add -A <paths>
git diff --binary --cached > change.patch
git reset --hard HEAD
```

(Or write a single commit with `git format-patch -1 --binary --stdout <commit> > change.patch`.)

Compute the root tree hash of `HEAD` with only the patch applied, using a temporary index:

```sh
idx=$(mktemp)
GIT_INDEX_FILE="$idx" git read-tree HEAD
GIT_INDEX_FILE="$idx" git apply --cached --whitespace=nowarn change.patch
GIT_INDEX_FILE="$idx" git write-tree
rm -f "$idx"
```

Put the patch file path and that tree hash on one line inside a fenced `kogen-commit` block in your request:

````markdown
## Problem

<what is wrong>

## Need

<what the patch does>

```kogen-commit
change.patch <root tree hash>
```
````

A block quoted inside another code fence does not count; of any others, the last counts. The patch file may be a provided file or an untracked file in the checkout.

The landed commit holds the applied change (with the `Kogen-Intent` trailer). The Intent's `.kogen/intents/<slug>/` folder is not part of it and stays uncommitted in your checkout. The patch file is not part of the landed commit: Build removes it from the checkout after landing and leaves it in place after a refusal.

Build refuses the change, and lands nothing, when the `kogen-commit` block is malformed (`intent/proven_commit`), when the named file is missing or not a regular file in the checkout (`intent/proven_patch`), when the patch does not apply to `HEAD` (`candidate/proven_apply`), when the resulting tree differs from the named hash (`candidate/proven_tree`), when the Intent has no scenario (`candidate/no_scenario`), when `HEAD` moved (`candidate/proven_base`), when a check fails (`candidate/proven_red`), when Review finds a blocking fault (`candidate/review_blocked`, which cannot be resumed), or when a check or Review edits the applied tree (`candidate/proven_changed`).

To try again, fix the change, regenerate the patch file against `HEAD` and place it in the checkout, recompute the root tree hash, update the hash in the request, discard any applied edits in the checkout (keeping the patch file), and shape and approve the request again.

## 5. Approve

```sh
kogen intent approve <slug>
kogen intent approve <slug> <sha256>
```

The first prints the card (source comparison, acceptance scenarios, protected files, and any `Allowed protected edits` bound in `Approval.AllowedProtected`) and exits with status 5 without approving.
The second approves with the hash the card prints and authorizes only those exact allowed protected paths (never the Intent's own files, Acceptance paths, or `.kogen/local/`), ending with:

```
Next: kogen intent build <slug>
```

## 6. Build

```sh
kogen intent build <slug>
```

The builder implements the Intent, Kogen verifies it and returns failures, an independent reviewer repairs defects, and one commit lands with your own Git identity.

```
building <slug>
kogen: building (round 1)
kogen: verifying (pass 1)
kogen: pass 1: all checks passed
kogen: reviewing (review 1)
kogen: review 1: approve, 0 blocking
kogen: committing
landed <slug> 03c89ee0 (Build e9acffc6)
  checks: acceptance 5/5, model not applicable, tests passed
  review: approved
```

A Build that stops says why in its last lines. After a provider failure, login expiry or interrupt, run `kogen intent resume <Build id>`.
For a Build blocked by a protected-file contradiction, run `kogen intent recover <Build id> --output <new directory>`.
For a Build that stopped as `no_progress`, correct the tree yourself, then run `kogen intent resume-corrected <Build id>` to read the correction plan and its SHA-256 digest; run it again with that digest to execute the correction (the original checks, a fresh independent review and one commit).
Errors and their next commands: [troubleshooting.md](troubleshooting.md).

## 7. Records and removal

Kogen's records of your runs stay in `.kogen/local/` in the repository, private and uncommitted; `kogen intent list` lists them.
To remove the program:

```sh
kogen uninstall
```

Uninstall removes the program and `~/.kogen/claude-code`. It keeps your saved logins and `~/.kogen/host-id`.
