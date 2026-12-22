Feature: Specify and link the Kogen run record
  This feature verifies that the run record specification documents the no-telemetry principle and every standard event and field emitted by Build and Shape, that LOOP-10 and REV-7 reference the run record directory, that Kogen passes its release version into run_start, and that after kogen intent build lands demo-feature, .kogen/local/results/demo-feature/build.json links .kogen/local/records/<run>.ndjson while refusals before any run omit run.

  Scenario: Landed Build links its run record and records Kogen version
    Then run-record-is-specified-and-linked: after a scripted Build lands "demo-feature" its build stage result has run equal to build_id and the run_start kogen_version matches kogen version

  Scenario: Shape links its run record in the shape stage result
    Then run-record-is-specified-and-linked: after a scripted Shape for "demo-feature" its shape stage result has run naming a record whose run_start has command "shape" and intent "demo-feature"

  Scenario: Refusal before any run omits run from the stage result
    Then run-record-is-specified-and-linked: an unapproved Build refusal for "demo-feature" writes a build stage result without run

  Scenario: Run record specification documents every emitted standard event and field
    Then run-record-is-specified-and-linked: "spec/reference/run-record.md" exists, contains the owner no-telemetry sentence, and names every standard event and field emitted by a scripted Build and Shape

  Scenario: LOOP-10 and REV-7 reference the run record path
    Then run-record-is-specified-and-linked: LOOP-10 and REV-7 both contain ".kogen/local/records"
