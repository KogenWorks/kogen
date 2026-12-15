package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

func TestAcceptanceGuidedModelsLineEndings(t *testing.T) {
	var fixture struct {
		BaseURL, Want string
		Loadable      bool
		Cases         []struct{ Name, Input string }
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_ACCEPTANCE_GUIDED_CRLF")), &fixture); err != nil {
		t.Fatalf("fixture: got %v, want valid JSON", err)
	}
	for _, c := range fixture.Cases {
		t.Run(c.Name, func(t *testing.T) {
			got, err := withBuildRole(c.Input, fixture.BaseURL)
			if err != nil {
				t.Fatalf("withBuildRole: got %v, want no error", err)
			}
			if strings.Contains(got, "\r") {
				t.Errorf("line endings: got a carriage return, want only LF")
			}
			if got != fixture.Want {
				t.Errorf("rewrite bytes: got %q, want %q", got, fixture.Want)
			}
			if fixture.Loadable {
				root := t.TempDir()
				models := filepath.Join(root, project.ModelsPath)
				if err := os.Mkdir(filepath.Dir(models), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(models, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				if _, err := project.LoadModels(root); err != nil {
					t.Errorf("project.LoadModels: got %v, want a loadable lineup", err)
				}
			}
		})
	}
}
