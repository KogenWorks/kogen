# Goal Loop, Overlap, and Context

### LOOP-1: Verified completion, batch order, and hooks

A nil `Goal` is refused before any model request in `GoalLoop.Run`, `GoalLoop.Resume`, and `Session.Round`. `GoalLoop` strips `finish` and `stuck` from sent tool definitions. After each turn, the goal is checked and only an empty unmet list returns `GoalReached`; an unsolicited `finish` call or a no-call answer cannot bypass an unmet goal. When a response batch contains a terminal call before another tool call, later calls still run, the last terminal call is recorded, and terminal calls append no output item. Intercepted `HandleCall` outputs pass without `Cut`, and a hook error stops the round and is returned unchanged.

### LOOP-2: Bounded stall escalation and single inactivity recovery

Reads on an unchanged tree never advance the stall counter. Revisiting a known `(tree, unmet)` pair after a tree-changing edit or `write_file` without reducing the best unmet count starts a fresh conversation carrying `Intent`, `Diff`, and the unmet items on stall 2, switches once to `Stronger` (starting one fresh conversation) on stall 3, and returns `GoalUnchanged` on stall 4; reducing the unmet count resets the stall counter. Without a tool action, tree change, or unmet-list change, the first inactive turn receives the prompt `Use a tool to investigate or repair the failure.`, the second consecutive inactive turn starts exactly one fresh recovery conversation, and a further consecutive inactive pair returns `GoalUnchanged` even after an intervening tool action. `GoalLoop.Resume` checks the goal before sending any request and returns `GoalReached` with zero turns when already satisfied.

### LOOP-3: Unhooked tool overlap and conflict serialization

Without response or call hooks, non-conflicting `list_files` calls execute concurrently while preserving original call order in the resulting conversation. A `write_file` overlapping a `read_file` target and a barrier `shell` call serialize in call order. When a streaming attempt fails or is cancelled, early-started calls are cancelled and joined and no partial result is published.

### LOOP-4: Context condensation, model context refusal, and honest usage

`loop.Direct` condenses an over-target reducible conversation at complete exchange boundaries using tool-less summarization requests whose attempt records carry `purpose: "condensation"`, keeping user messages and the newest exchange exact, prepending `loop.CondensedHeader`, and invoking `Condensed` with `Failed: false`. When condensation fails after sending at least one summarization request (such as an empty summary), `Condensed` is invoked once with `Failed: true`, the spent request count, and zero condensed fields, and the original input is kept if it fits the model context. Requests above the selected profile's documented `context_tokens` are refused with `loop/context_budget_exceeded` naming both byte counts before sending anything; irreducible requests above the input target but within `context_tokens` are sent whole. `UsageOf` reports `unknown` with all-nil counts on nil, missing, or inconsistent provider usage, and `SumUsage` returns nil for any category missing in any input or overflowing `int`.

### LOOP-5: Workspace snapshot and cut-read recovery

`tools.Tools.Snapshot` emits `SnapshotHeader`, `list_files`, numbered contents of small UTF-8 files (up to 4096 bytes each), and `(empty file)` for zero-byte files, listing binary and oversized files without content. It returns empty string when `read_file` or `list_files` is disabled, when more than 64 paths are listed, or when shown file bytes exceed 32768. In a `loop.Session`, a cut numbered `read_file` result emits `omitted_lines: [a, b]` excluding any trailing `(end_line ...)` notice line, persists the record in `session.json`, and causes a later numbered `read_file` (including after `ResumeSession`) that delivers lines in `[a, b]` to emit `recovers` with the earlier `call_id` and exact overlapping line count, while reads of another file or outside `[a, b]` omit `recovers`.
