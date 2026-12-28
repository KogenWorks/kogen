# Name the claude token variable in the docs

Slug: name-the-claude-token-variable-in-the-docs
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### name-the-claude-token-variable-in-the-docs

### Problem
`docs/getting-started.md` and `packaging/README.md` pipe `$CLAUDE_CODE_TOKEN` into `kogen provider login claude-code`. Claude Code's own variable is `CLAUDE_CODE_OAUTH_TOKEN`, which is also what the `kogen init` login hint and the reference under `spec/reference/` use. A person who has the token exported under Claude Code's name pipes an empty string. Kogen reads the token from standard input, not from either variable.

### Need
Both documents use `CLAUDE_CODE_OAUTH_TOKEN` in that command. No code, behaviour or component pin changes.

### Acceptance
Run from the repository root. It fails today.

```sh
! git grep -qw CLAUDE_CODE_TOKEN -- docs packaging && grep -qF '"$CLAUDE_CODE_OAUTH_TOKEN" | kogen provider login claude-code' docs/getting-started.md && grep -qF '"$CLAUDE_CODE_OAUTH_TOKEN" | kogen provider login claude-code' packaging/README.md
```
