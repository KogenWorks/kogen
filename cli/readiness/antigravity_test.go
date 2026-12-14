package readiness

import (
	"github.com/KogenAI/kogen-coordinator/project"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgyReadiness(t *testing.T) {
	root, bin := t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	writeProjectFile(t, root, project.ConfigPath, "version: 1\n")
	text := "models:\n"
	for _, n := range project.ModelRoles {
		text += "  " + n + ": {executor: antigravity, model: gemini-4-neon, effort: high}\n"
	}
	writeProjectFile(t, root, project.ModelsPath, text)
	in := Input{Home: t.TempDir()}
	if c := checkModels(root, in); c.Status != "fail" || !strings.Contains(c.Detail, "agy missing") || strings.Contains(c.Detail, "claude") {
		t.Fatal(c)
	}
	if err := os.WriteFile(filepath.Join(bin, "agy"), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if c := checkModels(root, in); c.Status == "fail" || !strings.Contains(c.Detail, "unverified") {
		t.Fatal(c)
	}
}
