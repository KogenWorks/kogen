Feature: Compact native shaping context
  Index-first navigation removes automatic source-body fan-out without losing
  mandatory contracts, exact source access, or native authority boundaries.

  Scenario: Default sequential Shape retains full settled context
    When I exercise compact context through native "shape"
    Then the compact context observations are:
      | exit_code                 | 0    |
      | optional_excerpts         | 0    |
      | optional_body_bytes       | 0    |
      | shared_root_revision      | true |
      | mandatory_exact           | true |
      | exact_tool_range          | true |
      | default_sequential        | true |
      | native_readiness          | true |
      | no_approval               | true |
      | head_index_unchanged      | true |
      | serialized_bytes_captured | true |

  Scenario: Refine preserves exact originals and proposals
    When I exercise compact context through native "refine"
    Then the compact context observations are:
      | exit_code                 | 0    |
      | optional_excerpts         | 0    |
      | optional_body_bytes       | 0    |
      | shared_root_revision      | true |
      | mandatory_exact           | true |
      | exact_tool_range          | true |
      | original_proposed_exact   | true |
      | native_readiness          | true |
      | no_approval               | true |
      | head_index_unchanged      | true |
      | serialized_bytes_captured | true |
