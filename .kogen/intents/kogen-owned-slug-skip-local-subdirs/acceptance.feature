Feature: Skip unusable entries in local slug ownership scans

  Scenario: Lookup skips a local subdirectory without reserving
    Given kogen-owned-slug-skip-local-subdirs: the local identity directory contains a subdirectory named "extra-dir"
    Then kogen-owned-slug-skip-local-subdirs: lookupSlug for "this-is-a-valid-long-slug-exceeding-forty-eight-characters" returns the clean checkout identity with no error and leaves it unreserved

  Scenario: Settlement skips a local subdirectory and reserves
    Given kogen-owned-slug-skip-local-subdirs: the local identity directory contains a subdirectory named "extra-dir"
    Then kogen-owned-slug-skip-local-subdirs: settleSlug for "this-is-a-valid-long-slug-exceeding-forty-eight-characters" returns the clean checkout identity with no error and leaves it reserved

  Scenario: A matching regular file still owns the slug
    Given kogen-owned-slug-skip-local-subdirs: the local identity directory contains a subdirectory named "extra-dir"
    And kogen-owned-slug-skip-local-subdirs: a regular local identity file named "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" contains "this-is-a-valid-long-slug-exceeding-forty-eight-characters"
    Then kogen-owned-slug-skip-local-subdirs: lookupSlug for "this-is-a-valid-long-slug-exceeding-forty-eight-characters" returns "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" with no error and leaves it reserved

  Scenario: An entry disappears before it can be read
    Given kogen-owned-slug-skip-local-subdirs: a regular local identity file named "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" contains "this-is-a-valid-long-slug-exceeding-forty-eight-characters"
    And kogen-owned-slug-skip-local-subdirs: an earlier matching entry is removed after listing and before reading
    Then kogen-owned-slug-skip-local-subdirs: ownedSlug for "this-is-a-valid-long-slug-exceeding-forty-eight-characters" returns "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" with no error and leaves it reserved
