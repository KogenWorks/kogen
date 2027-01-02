Feature: calc.is_even

  Scenario: Even numbers
    Given the input is 4
    When I check is_even
    Then result is True

  Scenario: Odd numbers
    Given the input is 3
    When I check is_even
    Then result is False

  Scenario: Non-integers
    Given the input is 1.5
    When I check is_even
    Then a TypeError is raised

  Scenario: Shaped Even numbers
    Given is-even: the input is 4
    When is-even: I check is_even
    Then is-even: result is True

  Scenario: Shaped Odd numbers
    Given is-even: the input is 3
    When is-even: I check is_even
    Then is-even: result is False

  Scenario: Shaped Non-integers
    Given is-even: the input is 1.5
    When is-even: I check is_even
    Then is-even: a TypeError is raised
