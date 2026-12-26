Feature: Tools and process custody

  @TOL-1
  Scenario: Root-contained read_file, binary and empty handling, line ranges, and size cap
    Given an isolated tools workspace
    When I exercise read_file containment, symlinks, binary and empty files, line arguments, notices, and the 4 MiB limit
    Then escaping paths and symlinks fail with outside_root without leaking bytes while in-root symlinks succeed
    And binary files return the binary notice without an error kind and empty files return (empty file)
    And malformed arguments, missing files, directories, and >4194304-byte files return exact classifications
    And start_line and end_line past EOF return the documented past-end notices

  @TOL-2
  Scenario: write_file mode preservation and protected path enforcement
    Given an isolated tools workspace
    When I exercise write_file creation, mode-preserving replacement, empty paths, folders, and protected paths via direct, symlink, and dangling link targets
    Then write_file reports created and replaced byte counts and preserves permissions on replacement
    And empty paths, directories, and direct or symlinked protected paths are refused without creating directories or changing bytes

  @TOL-2
  Scenario: Exact replace_text checks, ambiguity, binary refusal, and miss hints
    Given an isolated tools workspace
    When I exercise replace_text success, empty old_text precedence, missing and binary files, identical text, ambiguity, and CRLF or whitespace misses
    Then unique replacement updates the file and reports the 1-based match line and resulting line count
    And empty old_text fails before reading, missing files report not_found, binary files stay untouched, and identical text reports conflicting_arguments
    And ambiguous matches list up to 5 start lines with a more-occurrences note and single-match misses append CRLF and trimmed-whitespace hints

  @TOL-3
  Scenario: Printable-path list_files and portable RE2 search_text
    Given an isolated tools Git repository
    When I exercise list_files quoting, gitignore, missing and escaping paths, and search_text pattern validation and RE2 matching
    Then list_files prints printable UTF-8 verbatim, Go-quotes control and leading-quote names, honors gitignore, and formats empty listings
    And list_files refuses missing paths as not_found and escaping or top-anchored pathspecs as outside_root
    And search_text refuses NUL, empty, and non-RE2 patterns as git_failed before invoking Git, matches RE2 patterns, and formats empty matches

  @TOL-4
  Scenario: Fixed 16384-byte result cut and deterministic bounded shell handles
    Given an isolated tools workspace
    When I exercise tools.Cut forms and deterministic shell launch, yield, retrieval, long_wait, completion, and EndShellRound
    Then tools.Cut preserves fitting text, cuts numbered, line-aligned, and single-line text to at most 16384 valid UTF-8 bytes, and is idempotent
    And shell validates command/handle arguments, rejects unknown handles, passes 45s/30s/300s to ShellAfter, reports shell_wait and exit_status, and stops handles on EndShellRound

  @TOL-5
  Scenario: Foreign-kill refusal and process-group exit sweep
    Given an isolated tools workspace
    When I test foreign-kill commands in shell and sys.ForeignKill and run a background child with KillGroupOnExit
    Then foreign-kill patterns are refused with foreign_kill, matching rule, and RefusalText without starting a process while owned PIDs are allowed
    And KillGroupOnExit terminates spawned group descendants without altering exit status or stopping a pre-existing group
