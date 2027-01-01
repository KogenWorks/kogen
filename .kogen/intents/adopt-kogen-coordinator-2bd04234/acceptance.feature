Feature: Adopt kogen-coordinator 2bd04234218f

  This feature pins the new coordinator and keeps the history guard of GIT-7 narrow.

  Scenario: The history safety scenario passes with the adopted coordinator
    Then adopt-kogen-coordinator-2bd04234: cli selects the module "github.com/KogenAI/kogen-coordinator" at version "v0.0.0-20261231184929-2bd04234218f"
    And adopt-kogen-coordinator-2bd04234: the suite scenario "spec/features/07-committing.feature:101" passes

  Scenario: The history check allows only the run folder index restore
    Then adopt-kogen-coordinator-2bd04234: the history check accepts the Git invocation "reset -q 9466d7a742a381f06c2841edae83896211d2137c -- :(literal).kogen/runs/"
    And adopt-kogen-coordinator-2bd04234: the history check accepts the Git invocation "reset -q -- :(literal).kogen/runs/"
    And adopt-kogen-coordinator-2bd04234: the history check rejects the Git invocation "reset --hard HEAD"
    And adopt-kogen-coordinator-2bd04234: the history check rejects the Git invocation "reset -q HEAD~1"
    And adopt-kogen-coordinator-2bd04234: the history check rejects the Git invocation "reset -q -- calc.py"
