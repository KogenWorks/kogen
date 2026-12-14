Feature: Avoid published slug collisions
  This feature reproduces the published-only collision reported by TestReproPublishedSlugCollision on a8ce29d.
  The reported first attempt was this-is-a-very-5b41fa123a95ff7307a8c734987d1c9c, which settlement incorrectly returned with no error. The report did not supply its full raw input; the cases below use the repository's existing long-slug fixture and its initial candidates.

  Scenario: Settlement skips a published candidate owned by another slug
    Given kogen-slug-avoid-published-collision: a clean checkout publishes 1 initial shortened candidates for "kogen-coordinator-reject-dangling-local-configuration-links" with a different owner
    Then kogen-slug-avoid-published-collision: settleSlug returns the candidate at attempt 1 without error

  Scenario: Lookup skips a published candidate owned by another slug
    Given kogen-slug-avoid-published-collision: a clean checkout publishes 1 initial shortened candidates for "kogen-coordinator-reject-dangling-local-configuration-links" with a different owner
    Then kogen-slug-avoid-published-collision: lookupSlug returns the candidate at attempt 1 without error

  Scenario: Settlement reuses the candidate published for the same slug
    Given kogen-slug-avoid-published-collision: a clean checkout publishes 1 initial shortened candidates for "kogen-coordinator-reject-dangling-local-configuration-links" with a matching owner
    Then kogen-slug-avoid-published-collision: settleSlug returns the candidate at attempt 0 without error

  Scenario: Lookup reuses the candidate published for the same slug
    Given kogen-slug-avoid-published-collision: a clean checkout publishes 1 initial shortened candidates for "kogen-coordinator-reject-dangling-local-configuration-links" with a matching owner
    Then kogen-slug-avoid-published-collision: lookupSlug returns the candidate at attempt 0 without error

  Scenario: Settlement continues after two published collisions
    Given kogen-slug-avoid-published-collision: a clean checkout publishes 2 initial shortened candidates for "kogen-coordinator-reject-dangling-local-configuration-links" with a different owner
    Then kogen-slug-avoid-published-collision: settleSlug returns the candidate at attempt 2 without error
