Feature: Read commands refuse an explicitly empty project path
  This feature checks that context, intent list, intent inspect, intent preflight and intent usage refuse an explicitly empty --project value before selecting a checkout, and keep their other project selection behavior.

  Scenario: An explicitly empty --project is refused in both spellings by every read command
    Given cli-refuse-empty-project-on-reads: the kogen CLI built from the current sources
    And cli-refuse-empty-project-on-reads: a Kogen project folder "current-project"
    When cli-refuse-empty-project-on-reads: I run each of these kogen commands from the folder "current-project"
      | context --project=                             |
      | context --project ''                           |
      | intent list --json --project=                  |
      | intent list --json --project ''                |
      | intent inspect 0a1b2c3d --json --project=      |
      | intent inspect 0a1b2c3d --json --project ''    |
      | intent preflight demo-slug --json --project=   |
      | intent preflight demo-slug --json --project '' |
      | intent usage --json --project=                 |
      | intent usage --json --project ''               |
    Then cli-refuse-empty-project-on-reads: every run exits 2 with the invalid_argument error that names "--project" and carries no checkout or project data

  Scenario: Omitting --project selects the current directory
    Given cli-refuse-empty-project-on-reads: the kogen CLI built from the current sources
    And cli-refuse-empty-project-on-reads: a Kogen project folder "current-project"
    And cli-refuse-empty-project-on-reads: a Kogen project folder "supplied-project"
    When cli-refuse-empty-project-on-reads: I run each of these kogen commands from the folder "current-project"
      | context                           |
      | intent list --json                |
      | intent inspect 0a1b2c3d --json    |
      | intent preflight demo-slug --json |
      | intent usage --json               |
    Then cli-refuse-empty-project-on-reads: every run selects the folder "current-project" and not the folder "supplied-project"

  Scenario: A nonempty --project in either spelling selects the supplied directory from inside a different project
    Given cli-refuse-empty-project-on-reads: the kogen CLI built from the current sources
    And cli-refuse-empty-project-on-reads: a Kogen project folder "current-project"
    And cli-refuse-empty-project-on-reads: a Kogen project folder "supplied-project"
    When cli-refuse-empty-project-on-reads: I run each of these kogen commands from the folder "current-project"
      | context --project=<supplied-project>                           |
      | context --project <supplied-project>                           |
      | intent list --json --project=<supplied-project>                |
      | intent list --json --project <supplied-project>                |
      | intent inspect 0a1b2c3d --json --project=<supplied-project>    |
      | intent inspect 0a1b2c3d --json --project <supplied-project>    |
      | intent preflight demo-slug --json --project=<supplied-project> |
      | intent preflight demo-slug --json --project <supplied-project> |
      | intent usage --json --project=<supplied-project>               |
      | intent usage --json --project <supplied-project>               |
    Then cli-refuse-empty-project-on-reads: every run selects the folder "supplied-project" and not the folder "current-project"

  Scenario: A missing nonempty directory still returns project_unavailable and exits 3
    Given cli-refuse-empty-project-on-reads: the kogen CLI built from the current sources
    And cli-refuse-empty-project-on-reads: a Kogen project folder "current-project"
    And cli-refuse-empty-project-on-reads: no folder "missing-project"
    When cli-refuse-empty-project-on-reads: I run each of these kogen commands from the folder "current-project"
      | context --project=<missing-project>                           |
      | context --project <missing-project>                           |
      | intent list --json --project=<missing-project>                |
      | intent list --json --project <missing-project>                |
      | intent inspect 0a1b2c3d --json --project=<missing-project>    |
      | intent inspect 0a1b2c3d --json --project <missing-project>    |
      | intent preflight demo-slug --json --project=<missing-project> |
      | intent preflight demo-slug --json --project <missing-project> |
      | intent usage --json --project=<missing-project>               |
      | intent usage --json --project <missing-project>               |
    Then cli-refuse-empty-project-on-reads: every run exits 3 with the project_unavailable error and no checkout
