# Kogen

If you use a coding agent, its claim that a change is done is not proof that the change does what you asked.

- You shape a feature and approve an Intent with executable acceptance scenarios before any build. A request that already states Problem, Need and Acceptance with a check becomes the Intent without a model; every other request is shaped by the model.
- The Build implements the Intent, then runs the Intent's scenarios, if it has any, and your project's own checks.
- A reviewer that never sees the builder's conversation reviews the change and can repair it.
- A successful Build lands one commit in your own Git repository under your Git identity.
- Sign in with ChatGPT, a Claude subscription, an Anthropic API key, SuperGrok or a compatible endpoint.
- No telemetry: [run records](https://github.com/KogenWorks/kogen/blob/main/spec/reference/run-record.md) stay in the checkout, and project content goes to the model provider you choose.

More at [kogen.dev](https://kogen.dev).

## Components

```mermaid
flowchart TD
  kogen[kogen] --> setup[kogen-setup]
  kogen --> shaping[kogen-shaping]
  kogen --> build[kogen-build]
  build --> verification[kogen-verification]
  build --> review[kogen-review]
  kogen --> shared
  kogen -.->|optional| canon[kogen-canon]
  kogen -.->|optional| studio[Kogen Studio]
  subgraph shared["shared libraries"]
    coordinator[kogen-coordinator]
    executor[kogen-executor]
    loop[kogen-loop]
  end
  subgraph standalone
    doctor[kogen-doctor]
    context[kogen-context]
    credo[kogen_credo]
  end
  click kogen href "https://github.com/KogenWorks/kogen"
  click setup href "https://github.com/KogenWorks/kogen-setup"
  click shaping href "https://github.com/KogenWorks/kogen-shaping"
  click build href "https://github.com/KogenWorks/kogen-build"
  click verification href "https://github.com/KogenWorks/kogen-verification"
  click review href "https://github.com/KogenWorks/kogen-review"
  click coordinator href "https://github.com/KogenWorks/kogen-coordinator"
  click executor href "https://github.com/KogenWorks/kogen-executor"
  click loop href "https://github.com/KogenWorks/kogen-loop"
  click canon href "https://github.com/KogenWorks/kogen-canon"
  click doctor href "https://github.com/KogenWorks/kogen-doctor"
  click context href "https://github.com/KogenWorks/kogen-context"
  click credo href "https://github.com/KogenWorks/kogen_credo"
```

| Component | Role | Link |
| --- | --- | --- |
| kogen | the `kogen` command; assembles pinned components | [KogenWorks/kogen](https://github.com/KogenWorks/kogen) |
| kogen-setup | `kogen init` configures a project | [KogenWorks/kogen-setup](https://github.com/KogenWorks/kogen-setup) |
| kogen-shaping | turns a request into an Intent; approval | [KogenWorks/kogen-shaping](https://github.com/KogenWorks/kogen-shaping) |
| kogen-build | runs an approved Intent through to commit | [KogenWorks/kogen-build](https://github.com/KogenWorks/kogen-build) |
| kogen-verification | runs checks, scenarios, models; records evidence | [KogenWorks/kogen-verification](https://github.com/KogenWorks/kogen-verification) |
| kogen-review | independent review and repair | [KogenWorks/kogen-review](https://github.com/KogenWorks/kogen-review) |
| kogen-coordinator | project and Intent state, Git operations | [KogenWorks/kogen-coordinator](https://github.com/KogenWorks/kogen-coordinator) |
| kogen-executor | execution contracts, backend adapters | [KogenWorks/kogen-executor](https://github.com/KogenWorks/kogen-executor) |
| kogen-loop | agent loop library and CLI | [KogenWorks/kogen-loop](https://github.com/KogenWorks/kogen-loop) |
| kogen-canon | rules and checks per stack | [KogenWorks/kogen-canon](https://github.com/KogenWorks/kogen-canon) |
| kogen-doctor | standalone review for faults checks miss | [KogenWorks/kogen-doctor](https://github.com/KogenWorks/kogen-doctor) |
| kogen-context | standalone code search CLI for agents | [KogenWorks/kogen-context](https://github.com/KogenWorks/kogen-context) |
| kogen_credo | Credo checks for Elixir projects | [KogenWorks/kogen_credo](https://github.com/KogenWorks/kogen_credo) |

## Install

```sh
curl -fsSL https://get.kogen.dev | sh
```

Or with Homebrew. Homebrew 7 does not load formulae from third-party taps until the tap is trusted, so trust it first:

```sh
brew trust kogenworks/tap && brew install kogenworks/tap/kogen
```

Platforms: macOS arm64, macOS x86-64, Linux x86-64 and Linux arm64.
The full install page is [kogen.dev/get-started](https://kogen.dev/get-started/).
Check the install with `kogen version`.

## Quickstart

```console
$ kogen init
Initialized Kogen in <path>
Checks: tests
$ kogen intent shape <slug> request.md
Scenarios: 5 (4 fail now, 1 pass now)
Next: kogen intent approve <slug>
$ kogen intent approve <slug>          # prints the card and a hash
$ kogen intent approve <slug> <sha256>
Next: kogen intent build <slug>
$ kogen intent build <slug>
kogen: verifying (pass 1)
kogen: review 1: approve, 0 blocking
landed <slug> 03c89ee0 (Build e9acffc6)
  checks: acceptance 5/5, model not applicable, tests passed
  review: approved
```

Run these in your own Git repository, and keep `request.md` outside it.
If `kogen init` says `not signed in`, run `kogen provider login chatgpt` (or [another provider](docs/providers.md)), then run `kogen init` again.

## For coding agents

Agents working in a Kogen project: make changes through `kogen intent shape`, `approve` and `build`, and read the request, Intent and acceptance files in `.kogen/intents/<slug>/`.
Run `kogen help` for every command.

## Agent skills

- [shape-intent](https://github.com/KogenWorks/kogen/blob/main/skills/shape-intent/SKILL.md): turn a request into an Intent
- [build-intent](https://github.com/KogenWorks/kogen/blob/main/skills/build-intent/SKILL.md): approve an Intent and build it
- [verify-intent](https://github.com/KogenWorks/kogen/blob/main/skills/verify-intent/SKILL.md): check with evidence that an Intent is met
- [review-candidate](https://github.com/KogenWorks/kogen/blob/main/skills/review-candidate/SKILL.md): review a change against its Intent
- [qualify-build-project](https://github.com/KogenWorks/kogen/blob/main/skills/qualify-build-project/SKILL.md): check that a project is ready for Builds

To use them, copy the folders in `skills/` into your agent's skills directory, for example `.claude/skills/` for Claude Code or `.agents/skills/` for Codex.

## More

- [docs/getting-started.md](docs/getting-started.md): install to your first landed Build
- [docs/configuration.md](docs/configuration.md): `.kogen/project.yaml` and the model lineup
- [docs/providers.md](docs/providers.md): every provider compared, with its setup and what is qualified
- [docs/troubleshooting.md](docs/troubleshooting.md): each error message and the command that fixes it
- [docs/testing-rules.md](docs/testing-rules.md): which tests a change needs
- [spec/](https://github.com/KogenWorks/kogen/tree/main/spec): the specification, plus reference notes in `spec/reference/`
