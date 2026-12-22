package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

// The live trial of Kogen on itself (REL-3) runs configure() from test/live/projects/kogen.sh on
// what init wrote; it must accept the checks detection returns.
func TestSelfProjectConfiguresOnTheDetectedChecks(t *testing.T) {
	t.Parallel()
	const manifest, stepsDir = "cli/go.mod", "features/steps"
	detected := project.Detect(map[string]string{manifest: readScript(t, manifest)}, []string{manifest})
	config := project.RenderConfig(&project.Config{
		Setup:      detected.Setup,
		Fix:        detected.Fix,
		Checks:     detected.Checks,
		Protect:    detected.Protect,
		Acceptance: &project.Acceptance{Run: project.AcceptanceCommand(stepsDir, project.KogenRunner), StepsDir: stepsDir},
	})
	repo := t.TempDir()
	path := filepath.Join(repo, ".kogen/project.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(repoRoot(t), "test/live/projects/kogen.sh")
	env := append(os.Environ(), "KOGEN_SELF_REPO="+repo)
	if out, code := runIn(t, repo, env, "sh", "-ec", `. "$1"; configure`, "self", script); code != 0 {
		t.Fatalf("configure: got exit %d, want 0\n%s\non:\n%s", code, out, config)
	}
}
