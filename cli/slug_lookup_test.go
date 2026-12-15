package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadOnlySlugLookup(t *testing.T) {
	t.Parallel()
	const original = "kogen-coordinator-reject-dangling-local-configuration-links"
	tests := []struct {
		name    string
		dir     string
		settled string
	}{
		{name: "unmapped", settled: "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265"},
		{name: "local alternate", dir: ".kogen/local/slug-identities", settled: "kogen-coordinat-aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		{name: "published alternate", dir: "features/steps/.kogen-slug-identities", settled: "kogen-coordinat-cccccccccccccccccccccccccccccccc"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			project := t.TempDir()
			if tc.dir != "" {
				dir := filepath.Join(project, tc.dir)
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, tc.settled), []byte(original), 0600); err != nil {
					t.Fatal(err)
				}
			}
			got, err := lookupSlug(project, original)
			if err != nil || got != tc.settled {
				t.Fatalf("lookupSlug() = %q, %v, want %q, nil", got, err, tc.settled)
			}
			if tc.dir == "" {
				if _, err := os.Stat(filepath.Join(project, ".kogen/local/slug-identities")); !os.IsNotExist(err) {
					t.Fatalf("slug identities stat error = %v, want not exist", err)
				}
			}
		})
	}
}

func TestSlugLookupAndSettlementSkipLocalDirectory(t *testing.T) {
	t.Parallel()
	const raw = "kogen-coordinator-reject-dangling-local-configuration-links"
	const want = "kogen-coordinat-1d4dd4aac098a0d80f3d4d771c585265"
	project := t.TempDir()
	dir := filepath.Join(project, ".kogen/local/slug-identities")
	if err := os.MkdirAll(filepath.Join(dir, "extra-dir"), 0700); err != nil {
		t.Fatal(err)
	}
	got, err := lookupSlug(project, raw)
	if err != nil || got != want {
		t.Fatalf("lookupSlug() = %q, %v, want %q, nil", got, err, want)
	}
	if _, err := os.Stat(filepath.Join(dir, want)); !os.IsNotExist(err) {
		t.Fatalf("reservation stat error = %v, want not exist", err)
	}
	got, err = settleSlug(project, raw)
	if err != nil || got != want {
		t.Fatalf("settleSlug() = %q, %v, want %q, nil", got, err, want)
	}
	owner, err := os.ReadFile(filepath.Join(dir, want))
	if err != nil || string(owner) != raw {
		t.Fatalf("reservation = %q, %v, want %q, nil", owner, err, raw)
	}
}

func TestReadOnlySlugLookupSkipsOccupiedIdentity(t *testing.T) {
	const raw = "kogen-coordinator-reject-dangling-local-configuration-links"
	for _, base := range []string{".kogen/intents", ".kogen/local/shaping", ".kogen/local/slug-identities"} {
		t.Run(base, func(t *testing.T) {
			project := t.TempDir()
			name := filepath.Join(project, base, shortenedSlug(raw, 0))
			if base == ".kogen/local/slug-identities" {
				if err := os.MkdirAll(filepath.Dir(name), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(name, []byte("another-owner"), 0600); err != nil {
					t.Fatal(err)
				}
			} else if err := os.MkdirAll(name, 0700); err != nil {
				t.Fatal(err)
			}
			lookup, err := lookupSlug(project, raw)
			if err != nil {
				t.Fatal(err)
			}
			settled, err := settleSlug(project, raw)
			if err != nil || lookup != settled || lookup == filepath.Base(name) {
				t.Fatalf("lookup %q, settlement %q, error %v", lookup, settled, err)
			}
		})
	}
}

func TestPreflightSlugLookupReadError(t *testing.T) {
	c := factProject(t)
	root := c["root"].(string)
	if err := os.WriteFile(filepath.Join(root, ".kogen/local/slug-identities"), []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	_, code := localRead([]string{"intent", "preflight", "kogen-coordinator-reject-dangling-local-configuration-links", "--json", "--project", root})
	if code != 70 {
		t.Fatalf("filesystem error reported as exit %d rather than internal error", code)
	}
}
