# End the interrupt test when its Build ends

Slug: interrupt-test-ends-with-its-build
Model: not applicable — the request is the whole contract
Acceptance:

## Feasibility

- none

## Source comparison

- addressed: the request below is the whole contract, quoted unchanged.

## Request

### End the interrupt test when its Build ends

Slug: interrupt-test-ends-with-its-build

### Problem

`TestInterruptedBuildReturnsTheSignalsExitCode` in `cli/consumes/kogen-build/build_test.go` waits until the Build's model request is open, and waits for ever when the Build ends before that. This happens when a component does not fit, for example a new kogen-review with the kogen-build before it. The other tests of the package then wait behind it. On 1 January the package stood still for eleven minutes, and would have done so until the limit of 40 minutes, while a Kogen release and a Studio release waited.

### Need

- When the Build ends before its model request is open, the test fails at once and shows how the Build ended.
- Other tests in `cli/consumes` that wait for such a signal in the same way are changed likewise; the Intent names them.
- What the tests prove stays the same.

### Acceptance

1. With a Build that is refused before it asks the model, the test fails within ten seconds and prints the Build's exit code and error.
2. With the components Kogen has now, the whole package passes as before.
