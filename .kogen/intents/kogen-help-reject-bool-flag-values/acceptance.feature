Feature: Reject values assigned to boolean flags in command help

  Background:
    Given kogen-help-reject-bool-flag-values: the checkout's kogen CLI in an isolated directory without an installed runtime

  Scenario: Assigned booleans are rejected by command help
    Then kogen-help-reject-bool-flag-values: these invocations produce the specified results
      | arguments                        | exit | format | stdout                                                |
      | intent list --json=1 --help       | 2    | line   | kogen intent list: unknown option '--json=1'          |
      | intent list --json=1 -h           | 2    | line   | kogen intent list: unknown option '--json=1'          |
      | intent list --json= --help        | 2    | line   | kogen intent list: unknown option '--json='           |
      | intent list --json= -h            | 2    | line   | kogen intent list: unknown option '--json='           |
      | intent usage --lineage=1 --help   | 2    | line   | kogen intent usage: unknown option '--lineage=1'       |
      | intent usage --lineage=1 -h       | 2    | line   | kogen intent usage: unknown option '--lineage=1'       |
      | intent usage --lineage= --help    | 2    | line   | kogen intent usage: unknown option '--lineage='        |
      | intent usage --lineage= -h        | 2    | line   | kogen intent usage: unknown option '--lineage='        |
      | intent list --help --json=1       | 2    | line   | kogen intent list: unknown option '--json=1'          |
      | intent preflight --json=1 --help  | 2    | line   | kogen intent preflight: unknown option '--json=1'     |
      | context --json=1 --help           | 2    | line   | kogen context: unknown option '--json=1'              |
      | provider list --json=1 --help     | 2    | line   | kogen provider list: unknown option '--json=1'        |

  Scenario: Supported help invocations keep their command pages
    Then kogen-help-reject-bool-flag-values: these invocations produce the specified results
      | arguments                           | exit | format | stdout                                                                     |
      | intent list --json --help            | 0    | usage  | Usage: kogen intent list [--json] [--project DIR] [--limit N] [--cursor CURSOR] |
      | intent list --json -h                | 0    | usage  | Usage: kogen intent list [--json] [--project DIR] [--limit N] [--cursor CURSOR] |
      | intent usage --lineage --help        | 0    | usage  | Usage: kogen intent usage [run-id] [options]                                   |
      | intent usage --lineage -h            | 0    | usage  | Usage: kogen intent usage [run-id] [options]                                   |
      | intent list --project=/tmp --help    | 0    | usage  | Usage: kogen intent list [--json] [--project DIR] [--limit N] [--cursor CURSOR] |
      | intent list --help -- --json=1       | 0    | usage  | Usage: kogen intent list [--json] [--project DIR] [--limit N] [--cursor CURSOR] |

  Scenario: Normal parsing keeps its existing diagnostics without help
    Then kogen-help-reject-bool-flag-values: these invocations produce the specified results
      | arguments                | exit | format | stdout                                                                                                                                                                 |
      | intent list --json=1      | 2    | json   | {"checkout":null,"data":null,"error":{"class":"intent","detail":"kogen intent list: unknown option '--json'","paths":[],"reason":"invalid_argument"},"kind":"intents","schema_version":1} |
      | intent usage --lineage=1  | 2    | json   | {"checkout":null,"data":null,"error":{"class":"intent","detail":"kogen intent usage: unknown option '--lineage'","paths":[],"reason":"invalid_argument"},"kind":"usage","schema_version":1} |
