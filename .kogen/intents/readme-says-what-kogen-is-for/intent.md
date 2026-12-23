# Explain Kogen's problem and parts in the README

Slug: readme-says-what-kogen-is-for
Model: not applicable — documentation only, no state
Acceptance:
- .kogen/intents/readme-says-what-kogen-is-for/acceptance.feature
- features/steps/readme-says-what-kogen-is-for__steps.js

A visitor to README.md could not tell what problem Kogen solves, what it looks like or what its parts are. README.md is rewritten for developers who use coding agents, in short, plain, precise text with no hype, flattery or marketing words. The exact components, roles, URLs, edges, groups and transcript are the values in acceptance.feature.

**Introduction**, between the title and the first `##`:
- One sentence naming the problem and who has it, containing `coding agent`. It starts from this: a coding agent's own claim that a change is done is not proof that it does what was asked.
- Then four to six feature lines as a list, chosen from these checkable facts:
  - You shape a feature and approve an Intent with executable acceptance scenarios before any build.
  - The Build implements it, then runs those scenarios and your project's own checks.
  - A reviewer that never sees the builder's conversation reviews and can repair it.
  - A successful Build lands one commit in your own Git repository under your Git identity.
  - Sign in with ChatGPT, a Claude subscription, an Anthropic API key, SuperGrok or a compatible endpoint.
  - No telemetry: run records stay in the checkout (spec/reference/run-record.md). Project content does go to the model provider you choose, so do not claim nothing leaves the machine.
  - Apache-2.0, for macOS and Linux.
- A link to https://kogen.dev.

**First `##` section**: one `mermaid` block starting with `flowchart`, and below it a table with each component's role and Markdown link.
- All 13 components are public at https://github.com/KogenWorks/NAME. Each node is labelled with its NAME and has a `click` line to its URL. GitHub may not follow diagram links (unverified), so the table links are required too.
- Every line of the block after `flowchart` is a node, edge, `subgraph`, `end` or `click` statement.
- Draw exactly the edges in acceptance.feature. Dotted edges are labelled `optional`: kogen to kogen-canon (run from PATH when a knowledge job sets canon) and kogen to the node `Kogen Studio` (Kogen can read decisions and rules from it; it has no repository link and no table row).
- The edges are a simplified view of the code, not every import: README.md does not say they are all.
- Group `shared libraries` holds kogen-coordinator, kogen-executor and kogen-loop. Group `standalone` holds kogen-doctor, kogen-context and kogen_credo and has no edges.

**Quickstart** (`## Quickstart`): one terminal transcript in one code block replaces today's command block, `kogen init` output block, build output block and the sentences that introduce them. Command lines start with `$ `; the other lines are abbreviated output copied from docs/getting-started.md. Outside the block, keep the note that a missing sign-in (`not signed in`) is fixed with `kogen provider login chatgpt` (or another provider). A recorded clip or screenshot is out of scope.

**Unchanged**: both install commands, the Homebrew 7 note, platforms, the sign-in note's meaning, the agent instruction, existing links, LICENSE, docs/ and packaging/README.md. README.md stays under 160 lines.

**Earlier expectations**
- k-docs-concise-task-first: the README limit becomes 160 lines and its stale `kogenai/tap` line becomes `kogenworks/tap`. Its other README.md assertions still hold.
- k-doctor-fold: README.md may name the kogen-doctor repository; it still holds no `kogen doctor` command.
- k-readme-lineup: its README scenarios, including the 120-line limit and exact headings, are already failing and are superseded by this diagram and table.

This change retires .kogen/intents/k-readme-lineup/acceptance.feature.

This change retires .kogen/intents/k-readme-lineup/intent.md.

This change retires features/steps/k-readme-lineup__readme.js.

## Decisions
- Retire the k-readme-lineup Intent and its step file, because every one of its scenarios tests the README layout this change supersedes. (decision: D1, round 1) (evidence: .kogen/intents/k-readme-lineup/acceptance.feature; features/steps/k-readme-lineup__readme.js) (source: request)
- In the earlier README checks change only what the request makes false: the line limit and Homebrew line of k-docs-concise-task-first, and in k-doctor-fold the word doctor ban on README.md, which becomes a ban on the text kogen doctor. (decision: D2, round 1) (evidence: .kogen/intents/k-docs-concise-task-first/acceptance.feature; .kogen/intents/k-doctor-fold/acceptance.feature) (source: request)
- The diagram check reads the Markdown structure itself and adds no Mermaid parser. (decision: D3, round 1) (constraint: every line after flowchart is a node, edge, subgraph, end or click statement) (evidence: README.md) (source: request)
- Each of the 13 NAMEs has exactly one diagram node, one `click` line and one table row, and both URLs are exactly https://github.com/KogenWorks/NAME. (source: request)
- README.md has no link to the private repositories factory, studio or kogen-tasks under KogenWorks or KogenAI. (source: request)
- Doctor, context and credo sit in a "standalone" group with no edges. (source: request)
- A reviewer that never sees the builder's conversation reviews and can repair it. (source: request)
- No telemetry: run records stay in the checkout. Project content does go to the model provider you choose, so do not claim nothing leaves the machine. (source: request)
- Every other non-blank line of the transcript occurs in docs/getting-started.md. (evidence: docs/getting-started.md) (source: request)
- Needs human evaluation: README.md is short, plain, precise text with no hype, flattery or marketing words. No automatic step judges wording. (source: request)
- Needs human evaluation: README.md does not claim nothing leaves the machine. No automatic step judges this claim. (source: request)
- Needs human evaluation: the edges are a simplified view of the code, not every import, so README.md does not say they are all. No automatic step judges this claim. (source: request)
- Needs human evaluation: the first sentence names the problem and who has it, and each feature line states only one of the listed checkable facts. The scenarios check the structure only. (source: request)

## Source comparison
- Diagram, table, groups, edges and links: addressed (acceptance.feature, scenarios 2 and 3).
- Introduction structure and kogen.dev link: addressed (scenario 1). The meaning of the problem sentence and feature lines needs human evaluation (Decisions).
- One transcript, sign-in note, line limit, kept install commands, platforms, agent instruction and links: addressed (scenario 4).
- Plain wording, the privacy claim and the completeness claim about edges: need human evaluation (Decisions).
- LICENSE, docs/ and packaging/README.md unchanged: addressed as scope; Review checks the diff.
- Today's three Quickstart blocks: superseded by the one transcript.
- Earlier README expectations (80 and 120 line limits, `kogenai/tap`, the doctor word ban, the old lineup): superseded as listed above.
- Recorded clip or screenshot: omitted, out of scope.

## Tests
- The introduction has one sentence naming coding agents, four to six list items and a kogen.dev link: acceptance.feature scenario 1 (scenario)
- The first section draws the listed components, edges, groups and click links: acceptance.feature scenario 2 (scenario)
- The table gives each component's role and link and no private repository is linked: acceptance.feature scenario 3 (scenario)
- The Quickstart is one transcript and the kept content, line limit and relative links hold: acceptance.feature scenario 4 (scenario)
- README.md limit of 160 lines and the kogenworks Homebrew line: the updated k-docs-concise-task-first README scenario (scenario)
- README.md may name kogen-doctor but no kogen doctor command: the updated k-doctor-fold documentation scenario (scenario)

## Proof size
Most of the package is the step file and the reference README. No existing step can read a flowchart's nodes, edges, groups and click lines, the request forbids adding a Mermaid parser, and another Intent's bindings cannot be used, so the step file reads these Markdown forms itself. The feature lists the 13 components with their roles, URLs and edges because each is a stated value.

## Feasibility
- In a scratch copy the steps passed a reference README in all four scenarios, failed the unchanged README in all four, and rejected each of the seven wrong READMEs of controls.json at its named step. (scratch cucumber run)
