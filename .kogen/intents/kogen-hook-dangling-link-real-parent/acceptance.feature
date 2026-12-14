Feature: Resolve dangling links from their real parent
  This feature calls resolveReal in cli/internal/claudecode/hook.go with
  absolute paths under a real temporary root. In each fixture alias points to
  sub/dir, sub/protected represents the protected directory, and sub/existing.txt
  exists. Expected paths are relative to that root; $ROOT/ in a link target
  denotes an absolute target. Only canonicalization is under test.

  Scenario: Resolve a dangling relative link outside the protected directory
    Then kogen-hook-dangling-link-real-parent: resolving "alias/link" with link target "../missing.txt" returns "sub/missing.txt" under the real fixture root

  Scenario: Resolve a dangling relative link inside the protected directory
    Then kogen-hook-dangling-link-real-parent: resolving "alias/link" with link target "../protected/missing.txt" returns "sub/protected/missing.txt" under the real fixture root

  Scenario: Preserve an absolute dangling link target
    Then kogen-hook-dangling-link-real-parent: resolving "alias/link" with link target "$ROOT/sub/missing.txt" returns "sub/missing.txt" under the real fixture root

  Scenario: Preserve resolution of a non-dangling symlink
    Then kogen-hook-dangling-link-real-parent: resolving "alias/link" with link target "../existing.txt" returns "sub/existing.txt" under the real fixture root

  Scenario: Preserve a missing path under a real directory
    Then kogen-hook-dangling-link-real-parent: resolving "sub/dir/rest/missing.txt" without a final symlink returns "sub/dir/rest/missing.txt" under the real fixture root
