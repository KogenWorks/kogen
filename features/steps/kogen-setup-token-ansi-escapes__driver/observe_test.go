package claudecode

import (
	"bytes"
	"encoding/json"
	"os"
	"sync"
	"testing"
)

func TestAcceptanceSetupTokenANSI(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("KOGEN_SETUP_TOKEN_ANSI_FIXTURE"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Mode     string
		Inputs   [][]string
		Expected []string
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Inputs) == 0 || len(fixture.Inputs) != len(fixture.Expected) {
		t.Fatal("fixture must supply inputs and one expectation per input")
	}
	for i, input := range fixture.Inputs {
		var got string
		switch fixture.Mode {
		case "screen":
			var out bytes.Buffer
			screen := tokenScreen{mu: &sync.Mutex{}, out: &out, captured: &limitedBuffer{}}
			for _, part := range input {
				if _, err := screen.Write([]byte(part)); err != nil {
					t.Fatal(err)
				}
			}
			screen.flush()
			got = out.String()
		case "parser":
			if len(input) != 1 {
				t.Fatal("each parser input must contain one message")
			}
			got = parseSetupToken(input[0])
		default:
			t.Fatalf("got fixture mode %q, want screen or parser", fixture.Mode)
		}
		if want := fixture.Expected[i]; got != want {
			t.Errorf("%s case %d: got %q, want %q", fixture.Mode, i+1, got, want)
		}
	}
}
