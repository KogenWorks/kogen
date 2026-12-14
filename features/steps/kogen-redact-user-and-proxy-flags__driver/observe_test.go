package claudecode

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestAcceptanceUserProxySummaries(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("KOGEN_USER_PROXY_SUMMARY_FIXTURE"))
	if err != nil {
		t.Fatalf("TestAcceptanceUserProxySummaries: got fixture error %v, want readable input", err)
	}
	var rows []struct{ Input, Summary string }
	if err := json.Unmarshal(data, &rows); err != nil || len(rows) == 0 {
		t.Fatalf("TestAcceptanceUserProxySummaries: got %d cases and error %v, want nonempty cases and no error", len(rows), err)
	}
	s := &session{}
	for _, row := range rows {
		got := s.toolArguments(map[string]any{"command": row.Input})
		want := map[string]any{"command": row.Summary}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("TestAcceptanceUserProxySummaries: summary mismatch for %q: got %q, want %q", row.Input, got, want)
		}
	}
}
