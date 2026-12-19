Feature: Offer application generation from the main program
  This feature verifies that the main kogen binary provides the top-level
  generate command backed by kogen-setup/generate, forwards starting-point
  and extra flags, reports wrong arguments as a JSON usage error, and lists
  generate beside init in help.

  Scenario: Generate creates the application
    Given generate-command-in-main-program: a built kogen binary, an isolated empty home, an empty target directory and a local fixture menu
    When generate-command-in-main-program: kogen generate runs for stack "fixture-stack" and app "my_app" using the fixture menu
    Then generate-command-in-main-program: the command exits 0, creates "my_app/created.txt" with "sp1", and prints one JSON object naming that path with generator output on stderr

  Scenario: The caller's choices reach the generator
    Given generate-command-in-main-program: a built kogen binary, an isolated empty home, an empty target directory and a local fixture menu
    When generate-command-in-main-program: kogen generate runs for stack "fixture-stack" and app "my_app" with starting point 2 and extra flags "--alpha" and "--beta=two words"
    Then generate-command-in-main-program: the second starting point ran and received both flags literally

  Scenario: Wrong arguments are refused with the usage
    Given generate-command-in-main-program: a built kogen binary, an isolated empty home and an empty target directory
    When generate-command-in-main-program: kogen generate runs with only the positional argument "fixture-stack"
    Then generate-command-in-main-program: the command exits 2, leaves the target directory empty, and prints a JSON usage error naming the options and positionals

  Scenario: Help lists the command
    Given generate-command-in-main-program: a built kogen binary
    When generate-command-in-main-program: kogen help runs
    Then generate-command-in-main-program: the help output lists generate with a one-line description beside init
