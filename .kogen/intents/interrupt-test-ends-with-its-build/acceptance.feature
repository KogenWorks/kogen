# "What the tests prove stays the same."
# model: none — only test waits change; each ends on its signal or on the end of what it waits for, and no product state or order changes
# Tests in cli/consumes that wait in the same way and are changed likewise:
#   kogen-build: TestInterruptedBuildReturnsTheSignalsExitCode
#   kogen-build: TestResumeContinuesAStoppedBuildAndLandsWithExitZero, TestResumeRefusalsAreSysErrorsWithTheirExit/HEAD_moved
#   kogen-loop: TestLoginToChatGPTStopsOnAnInterrupt
#   kogen-loop: TestRunInterruptedWhileRunningReturnsTheInterruptAndTerminateStopsTheCommand
Feature: End the interrupt test when its Build ends

  Scenario: The interrupt test of a Build refused before it asks the model fails at once
    Given interrupt-test-ends: a private copy of cli whose Build is refused because nobody is signed in
    When interrupt-test-ends: the tests "TestInterruptedBuildReturnsTheSignalsExitCode" of "kogen-build" run
    Then interrupt-test-ends: these tests fail within ten seconds and print "exit 4" and "provider/login":
      | test                                                |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGINT  |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGTERM |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGHUP  |

  Scenario: The resume tests of a Build refused before it asks the model fail at once
    Given interrupt-test-ends: a private copy of cli whose Build is refused because nobody is signed in
    When interrupt-test-ends: the tests "TestResumeContinuesAStoppedBuildAndLandsWithExitZero|TestResumeRefusalsAreSysErrorsWithTheirExit" of "kogen-build" run
    Then interrupt-test-ends: these tests fail within ten seconds and print "exit 4" and "provider/login":
      | test                                                 |
      | TestResumeContinuesAStoppedBuildAndLandsWithExitZero |
      | TestResumeRefusalsAreSysErrorsWithTheirExit/HEAD_moved |

  Scenario: The sign-in interrupt test fails at once when the sign-in ends before it waits
    Given interrupt-test-ends: a private copy of cli whose sign-in is to a provider that does not exist
    When interrupt-test-ends: the tests "TestLoginToChatGPTStopsOnAnInterrupt" of "kogen-loop" run
    Then interrupt-test-ends: these tests fail within ten seconds and print "no-such-provider" and "Login":
      | test                                 |
      | TestLoginToChatGPTStopsOnAnInterrupt |

  Scenario: The command interrupt test fails at once when the command ends before it says it is up
    Given interrupt-test-ends: a private copy of cli whose command ends with status 3 at once
    When interrupt-test-ends: the tests "TestRunInterruptedWhileRunningReturnsTheInterruptAndTerminateStopsTheCommand" of "kogen-loop" run
    Then interrupt-test-ends: these tests fail within ten seconds and print "Run" and "ended":
      | test                                                                          |
      | TestRunInterruptedWhileRunningReturnsTheInterruptAndTerminateStopsTheCommand |

  Scenario: With the components Kogen has now the changed packages pass as before
    When interrupt-test-ends: all tests of "kogen-build" and "kogen-loop" run in this checkout
    Then interrupt-test-ends: no test fails or is skipped and these pass:
      | test                                                                          |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGINT                          |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGTERM                         |
      | TestInterruptedBuildReturnsTheSignalsExitCode/SIGHUP                          |
      | TestResumeContinuesAStoppedBuildAndLandsWithExitZero                          |
      | TestResumeRefusalsAreSysErrorsWithTheirExit/HEAD_moved                        |
      | TestLoginToChatGPTStopsOnAnInterrupt                                          |
      | TestRunInterruptedWhileRunningReturnsTheInterruptAndTerminateStopsTheCommand |
