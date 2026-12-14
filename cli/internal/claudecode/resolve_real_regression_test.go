package claudecode

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveRealDanglingLinkInSymlinkedParent(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target string
		want   string
	}{
		{"outside", "../missing.txt", "sub/missing.txt"},
		{"inside", "../protected/missing.txt", "sub/protected/missing.txt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			realRoot, err := filepath.EvalSymlinks(root)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(realRoot, "sub", "dir"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join("sub", "dir"), filepath.Join(realRoot, "alias")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(tc.target, filepath.Join(realRoot, "sub", "dir", "link")); err != nil {
				t.Fatal(err)
			}
			got := resolveReal(filepath.Join(realRoot, "alias", "link"))
			want := filepath.Join(realRoot, tc.want)
			if got != want {
				t.Errorf("resolveReal: got %q, want %q", got, want)
			}
		})
	}
}
