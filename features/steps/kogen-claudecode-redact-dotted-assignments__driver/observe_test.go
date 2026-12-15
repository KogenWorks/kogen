package claudecode

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestAcceptanceDottedAssignmentSummaries(t *testing.T) {
	t.Parallel()
	var rows []struct{ Input, Summary string }
	if err := json.NewDecoder(os.Stdin).Decode(&rows); err != nil || len(rows) == 0 {
		t.Fatalf("TestAcceptanceDottedAssignmentSummaries: got %d cases and error %v, want nonempty cases and no error", len(rows), err)
	}
	s := &session{}
	for _, row := range rows {
		got := s.toolArguments(map[string]any{"command": row.Input})
		want := map[string]any{"command": row.Summary}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("TestAcceptanceDottedAssignmentSummaries: summary mismatch for %q: got %#v, want %#v", row.Input, got, want)
		}
	}
}
