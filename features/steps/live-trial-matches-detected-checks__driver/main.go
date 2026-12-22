// Prints the project configuration made of exactly what project.Detect returns for a tracked Go
// module manifest plus the bundled acceptance runner. Run from cli/ with the manifest's tracked path.
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/KogenAI/kogen-coordinator/project"
)

func main() {
	manifest := os.Args[1]
	text, err := os.ReadFile(filepath.Join("..", manifest))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	detected := project.Detect(map[string]string{manifest: string(text)}, []string{manifest})
	const stepsDir = "features/steps"
	fmt.Print(project.RenderConfig(&project.Config{
		Setup:      detected.Setup,
		Fix:        detected.Fix,
		Checks:     detected.Checks,
		Protect:    detected.Protect,
		Acceptance: &project.Acceptance{Run: project.AcceptanceCommand(stepsDir, project.KogenRunner), StepsDir: stepsDir},
	}))
}
