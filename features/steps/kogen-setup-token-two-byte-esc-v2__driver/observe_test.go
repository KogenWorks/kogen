package claudecode

import (
	"encoding/json"
	"os"
	"testing"
)

func TestAcceptanceSetupTokenTwoByteESC(t *testing.T) {
	var cases []struct {
		Name, Screen, Want string
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_SETUP_TOKEN_TWO_BYTE_CASES")), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("got no setup-token cases, want at least one")
	}
	for _, tc := range cases {
		if got := parseSetupToken(tc.Screen); got != tc.Want {
			t.Errorf("setup-token result mismatch (%s): got %q, want %q", tc.Name, got, tc.Want)
		}
	}
}
