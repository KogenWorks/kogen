Feature: The live trial on Kogen itself requires the checks init detects

  This feature runs without a model: it takes the Go checks from project.Detect, as init does.

  Scenario: The self project configures on exactly the detected checks
    Given live-trial-matches-detected-checks: a configuration of exactly what project.Detect returns for a tracked "cli/go.mod" plus the bundled acceptance runner
    When live-trial-matches-detected-checks: configure from "test/live/projects/kogen.sh" runs on it
    Then live-trial-matches-detected-checks: configure exits zero
    And live-trial-matches-detected-checks: the detected checks stay and "self-go-race" and "self-spec" are added
    And live-trial-matches-detected-checks: configure fails naming the check when one of these is missing or does not run in cli:
      | go-format |
      | go-vet    |
      | go-test   |
    And live-trial-matches-detected-checks: configure fails without writing when the configuration has:
      | no Go module setup                 |
      | no bundled runner                  |
      | no matching require argument       |
      | a second matching require argument |

  Scenario: A Go test keeps the script and detection together
    Given live-trial-matches-detected-checks: a disposable copy of "cli" and "test/live"
    Then live-trial-matches-detected-checks: a Go test in cli that runs "kogen.sh" on the checks from project.Detect passes
    And live-trial-matches-detected-checks: that Go test fails when the script also requires the check "go-build"
    And live-trial-matches-detected-checks: that Go test fails when project.Detect stops returning "go-vet"

  Scenario: SET-10 describes the Go checks detection returns
    Then live-trial-matches-detected-checks: the Go bullet of SET-10 names these checks and commands:
      | go-format | gofmt -l .             |
      | go-vet    | go vet ./...           |
      | go-test   | go test -vet=off ./... |
    And live-trial-matches-detected-checks: the Go bullet of SET-10 names no "go-build" check
