package main

import (
	"os"
	"strings"
	"testing"
)

func TestProviderListRuntimeSingleExecuteBit(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode os.FileMode
	}{
		{"owner", 0o100},
		{"group", 0o010},
		{"other", 0o001},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			path := installRuntimeFile(t, home)
			if err := os.Chmod(path, tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Setenv("HOME", home)
			code, out := runCaptured(t, "provider", "list")
			want := "claude-code runtime: Claude Code 2.1.318 installed (" + path + ")"
			if code != 0 || !strings.Contains("\n"+out, "\n"+want+"\n") {
				t.Fatalf("got exit %d and output %q, want exit 0 and line %q", code, out, want)
			}
		})
	}
}
