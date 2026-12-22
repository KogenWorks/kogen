Feature: The shipped Claude Code adapter ignores unknown system events before init

  This feature feeds event lines to the round code that Shape and Build use, in cli/internal/claudecode.
  The steps add the round's session and checkout to each event, and the accepted gate fields to the init event.

  Scenario: A round with an unknown system event before init finishes and counts the event
    When shipped-adapter-ignores-startup-events: a round receives these events and the stream ends:
      | {"type":"system","subtype":"dev_intent"}                                                      |
      | {"type":"system","subtype":"init"}                                                            |
      | {"type":"result","subtype":"success","is_error":false,"result":"done","structured_output":{}} |
    Then shipped-adapter-ignores-startup-events: every event is accepted
    And shipped-adapter-ignores-startup-events: the round finishes without an error
    And shipped-adapter-ignores-startup-events: its executor_round_ended event has exactly these ignored_events:
      | system/dev_intent | 1 |

  Scenario: A compact_boundary event before init is only counted
    When shipped-adapter-ignores-startup-events: a round receives these events and the stream ends:
      | {"type":"system","subtype":"compact_boundary","compact_metadata":{"trigger":"auto","pre_tokens":1000}} |
      | {"type":"system","subtype":"init"}                                                                     |
      | {"type":"result","subtype":"success","is_error":false,"result":"done","structured_output":{}}          |
    Then shipped-adapter-ignores-startup-events: every event is accepted
    And shipped-adapter-ignores-startup-events: its executor_round_ended event has exactly these ignored_events:
      | system/compact_boundary | 1 |
    And shipped-adapter-ignores-startup-events: no "executor_context_compacted" event is emitted

  Scenario: Another event type before init still fails the round
    When shipped-adapter-ignores-startup-events: a round receives these events and the stream ends:
      | {"type":"system","subtype":"dev_intent"} |
      | {"type":"assistant"}                     |
    Then shipped-adapter-ignores-startup-events: only the last event is refused, with reason "protocol" and this detail:
      """
      the first event was "assistant/", not system/init
      """

  Scenario: The documented startup events are not counted and init is still required
    When shipped-adapter-ignores-startup-events: a round receives these events and the stream ends:
      | {"type":"system","subtype":"hook_started"}   |
      | {"type":"system","subtype":"hook_response"}  |
      | {"type":"system","subtype":"plugin_install"} |
      | {"type":"system","subtype":"dev_intent"}     |
    Then shipped-adapter-ignores-startup-events: every event is accepted
    And shipped-adapter-ignores-startup-events: the round has counted exactly these ignored events:
      | system/dev_intent | 1 |
    And shipped-adapter-ignores-startup-events: the round does not succeed
