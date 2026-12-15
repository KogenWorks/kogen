package claudecode

import (
	"bytes"
	"testing"
)

func TestRedactWriter(t *testing.T) {
	tests := []struct {
		name, secret, mark string
		chunks             []string
		want               string
	}{
		{"empty secret", "", "[redacted]", []string{"plain"}, "plain"},
		{"repeated and split", "token", "[redacted]", []string{"token beginning token to", "ken tail"}, "[redacted] beginning [redacted] [redacted] tail"},
		{"literal marker", "]x", "[redacted]", []string{"]x", "x"}, "[redacted]x"},
		{"nonoverlapping", "aba", "X", []string{"ab", "aba"}, "Xba"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			w := newRedactWriter(&out, tc.secret, tc.mark)
			for _, chunk := range tc.chunks {
				n, err := w.Write([]byte(chunk))
				if err != nil || n != len(chunk) {
					t.Fatalf("Write got (%d, %v), want (%d, nil)", n, err, len(chunk))
				}
			}
			if err := w.Flush(); err != nil {
				t.Fatalf("Flush got %v, want nil", err)
			}
			if got := out.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
