Feature: Goal loop, tool overlap, and context management

  @LOOP-1
  Scenario: Verified completion, terminal batch ordering, and hook precedence
    Given an isolated Go library workspace
    When I exercise nil goals, stripped finish/stuck definitions, unsolicited finish, mixed terminal batches, HandleCall, and hook errors
    Then nil goals are refused before any request in GoalLoop.Run, GoalLoop.Resume, and Session.Round
    And finish and stuck are stripped from GoalLoop definitions and cannot bypass an unmet goal
    And a mixed batch executes calls after a terminal call, records the last terminal call, and omits terminal outputs
    And HandleCall outputs pass uncut and a hook error stops the round unchanged

  @LOOP-2
  Scenario: Bounded stall escalation and single inactivity recovery
    Given an isolated Go library workspace
    When I drive GoalLoop through read turns, progress reset, repeated no-op edits, consecutive inactive turns, and already-met Resume
    Then reads never advance the stall counter and progress resets it
    And revisiting a known tree and unmet list triggers fresh conversation on stall 2, Stronger once on stall 3, and GoalUnchanged on stall 4
    And consecutive inactive turns nudge once, trigger exactly one fresh recovery conversation, and then stop with GoalUnchanged
    And GoalLoop.Resume returns GoalReached with zero turns when the goal is already met

  @LOOP-3
  Scenario: Unhooked tool overlap preserves order and serializes conflicts
    Given an isolated Go library workspace
    When I run unhooked concurrent list_files, conflicting write-then-read, barrier shell calls, and failing or cancelled streamed attempts
    Then non-conflicting list_files calls overlap concurrently and return outputs in original call order
    And conflicting writes and shell barriers serialize in call order
    And failing or cancelled attempts cancel and join early-started calls without publishing partial output

  @LOOP-4
  Scenario: Context condensation, failed condensation disclosure, model context refusal, and honest usage
    Given an isolated Go library workspace
    When I run condensation, failed condensation, model context overflow, irreducible over-target input, and usage accounting
    Then over-target reducible history condenses with purpose condensation, keeps user messages exact, prepends CondensedHeader, and discloses success
    And a failed summarization discloses Failed true once and keeps the original input when it fits context
    And exceeding documented context_tokens fails with loop/context_budget_exceeded naming both sizes while irreducible within-context input sends whole
    And UsageOf and SumUsage preserve unknown, inconsistent, missing, and overflowing categories as nil

  @LOOP-5
  Scenario: Workspace snapshot bounds and formatting
    Given an isolated Go library workspace
    When I build workspace snapshots across small, empty, binary, 4096/4097-byte, disabled, 64/65-path, and 32768/32769-byte repositories
    Then small repositories emit SnapshotHeader, list_files, numbered small UTF-8 files, (empty file), and list-only entries for binary and >4096-byte files
    And snapshots return empty when read_file or list_files is disabled, paths exceed 64, or shown bytes exceed 32768

  @LOOP-5
  Scenario: Cut-read recovery across rounds and session resume
    Given an isolated Go library workspace
    When a cut numbered read_file with an end_line past EOF is followed by reads across ResumeSession
    Then the cut read emits omitted_lines excluding the EOF notice line and persists cut_reads in session.json
    And a resumed read covering omitted lines emits recovers with the original call_id and exact overlap count
    And reads of another file or outside the omitted range omit recovers
