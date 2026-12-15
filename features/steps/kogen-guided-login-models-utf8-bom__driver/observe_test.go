package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestAcceptanceGuidedModelsBOM(t *testing.T) {
	var fixture struct {
		Input   string
		BaseURL string
		Want    *string
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_ACCEPTANCE_GUIDED_BOM")), &fixture); err != nil {
		t.Fatalf("fixture: got %v, want valid JSON", err)
	}
	if fixture.Want == nil {
		if _, err := withBuildRole(fixture.Input, fixture.BaseURL); !errors.Is(err, errUnsupportedLineup) {
			t.Errorf("unsupported lineup: got %v, want errUnsupportedLineup (%v)", err, errUnsupportedLineup)
		}
		return
	}

	root := t.TempDir()
	modelsPath := filepath.Join(root, ".kogen", "models.yaml")
	if err := os.Mkdir(filepath.Dir(modelsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".kogen", "project.yaml"), []byte("version: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modelsPath, []byte(fixture.Input), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := project.LoadConfig(root); err != nil {
		t.Fatalf("original lineup LoadConfig: got %v, want no error", err)
	}

	got, err := withBuildRole(fixture.Input, fixture.BaseURL)
	if err != nil {
		t.Fatalf("withBuildRole: got %v, want no error", err)
	}
	if got != *fixture.Want {
		t.Errorf("rewrite bytes: got %q, want %q", got, *fixture.Want)
	}
	if err := os.WriteFile(modelsPath, []byte(got), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := project.LoadConfig(root); err != nil {
		t.Errorf("rewritten lineup LoadConfig: got %v, want no error", err)
	}
}
