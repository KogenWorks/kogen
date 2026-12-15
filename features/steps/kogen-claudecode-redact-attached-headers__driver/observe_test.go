package claudecode

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestAcceptanceAttachedHeaderSummary(t *testing.T) {
	t.Parallel()
	var row struct{ Input, Want string }
	if err := json.NewDecoder(os.Stdin).Decode(&row); err != nil {
		t.Fatalf("TestAcceptanceAttachedHeaderSummary: got fixture error %v, want valid JSON", err)
	}
	s := &session{}
	got := s.toolArguments(map[string]any{"command": row.Input})
	want := map[string]any{"command": row.Want}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TestAcceptanceAttachedHeaderSummary: summary mismatch: got %#v, want %#v", got, want)
	}
}
