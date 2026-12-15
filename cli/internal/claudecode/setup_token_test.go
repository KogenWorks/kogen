package claudecode

import (
	"bytes"
	"sync"
	"testing"
)

func TestTokenScreenSplitMarker(t *testing.T) {
	var out bytes.Buffer
	screen := tokenScreen{mu: &sync.Mutex{}, out: &out, captured: &limitedBuffer{}}
	for _, part := range []string{"Open the browser.\nYour OAuth", " token:\n  fake-", "token_123\n"} {
		if _, err := screen.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := out.String(), "Open the browser.\n"; got != want {
		t.Errorf("forwarded output = %q, want %q", got, want)
	}
}

func TestTokenScreenWholeMarker(t *testing.T) {
	var out bytes.Buffer
	screen := tokenScreen{mu: &sync.Mutex{}, out: &out, captured: &limitedBuffer{}}
	for _, part := range []string{"Open the browser.\nYour OAuth token:\n  fake-token_123\n", "Store this token securely.\n"} {
		if _, err := screen.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
		if got, want := out.String(), "Open the browser.\n"; got != want {
			t.Errorf("forwarded output = %q, want %q", got, want)
		}
	}
}

func TestTokenScreenDecoratedMarker(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts []string
	}{
		{"whole", []string{"Open the browser.\nYo\x1b[1mur OAu\x1b[0mth token:\n  fake-token_123\n"}},
		{"split", []string{"Open the browser.\nYo\x1b[", "1mur OA", "uth to\x1b[0mken:\n  fake-", "token_123\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			screen := tokenScreen{mu: &sync.Mutex{}, out: &out, captured: &limitedBuffer{}}
			for _, part := range tc.parts {
				if _, err := screen.Write([]byte(part)); err != nil {
					t.Fatal(err)
				}
			}
			screen.flush()
			if got, want := out.String(), "Open the browser.\n"; got != want {
				t.Errorf("forwarded output = %q; expected %q", got, want)
			}
		})
	}
}

func TestParseSetupToken(t *testing.T) {
	for _, tc := range []struct {
		name, screen, want string
	}{
		{"trimmed token", "Open the browser.\nYour OAuth token:\n  fake-token_123 \t\n", "fake-token_123"},
		{"reported message", "Your \x1b7OAuth token:\n\x1b8sk-ant-oat01-abc_123\x1bM\nStore this token securely\n", "sk-ant-oat01-abc_123"},
		{"lower endpoint and neighbor", "Your OAuth token:\nfake\x1b0-\x1b1token_123\n", "fake-token_123"},
		{"upper endpoint and neighbor", "Your OAuth token:\nfake\x1b}-\x1b~token_123\n", "fake-token_123"},
		{"other short escapes", "Your OAuth token:\nfake\x1bO-\x1bQto\x1bWk\x1bYe\x1bZn\x1b\\_\x1b`123\x1bc\n", "fake-token_123"},
		{"below final range", "Your OAuth token:\nfake-token_123\x1b/\n", ""},
		{"above final range", "Your OAuth token:\nfake-token_123\x1b\x7f\n", ""},
		{"missing marker", "arbitrary-screen-text\n", ""},
		{"missing token", "Your OAuth token:\n \t\n", ""},
		{"wrapped token with terminal escapes", "Your OAuth token:\n  fake-\x1b[0m\r\n  token_\x1b[2K\n  123\x1b]0;title\x07\n", "fake-token_123"},
		{"nF and DCS", "Your OAuth token:\n  fa\x1b(Bke-\x1bP$qm\x1b\\token_123 \t\n", "fake-token_123"},
		{"nF and APC", "Your OAuth token:\n\tfake\x1b F-to\x1b_hidden\x1b\\ken_123  \n", "fake-token_123"},
		{"control string with escape in payload", "Your OAuth token:\n  fake-\x1bPabc\x1bXdef\x1b\\token_123\n", "fake-token_123"},
		{"incomplete CSI is invalid", "Your OAuth token:\n  fake-token_123\x1b[\n", ""},
		{"SOS and PM", "Your OAuth token:\n  fake-\x1bXhidden\x1b\\token\x1b^hidden\x1b\\_123 \n", "fake-token_123"},
		{"stops at blank line", "Your OAuth token:\n  fake-token_123\n\nnot-part-of-the-token\n", "fake-token_123"},
		{"stops at store this token line", "Your OAuth token:\n  fake-token_123\nStore this token securely.\nnot-part-of-the-token\n", "fake-token_123"},
		{"disallowed character", "Your OAuth token:\n  fake-token_123!\n", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parseSetupToken(tc.screen); got != tc.want {
				t.Errorf("parseSetupToken() = %q, want %q", got, tc.want)
			}
		})
	}
}
