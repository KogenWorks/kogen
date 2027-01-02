package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const ignoreWorkingModels = "/.kogen/models/"

func ignoreWorkingModelsInGit(project string) error {
	gitPath := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-path", "info/exclude")
	gitPath.Dir = project
	out, err := gitPath.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 128 {
		return nil
	}
	if err != nil {
		return fmt.Errorf("locating the git exclude file: %w", err)
	}
	exclude := strings.TrimSuffix(string(out), "\n")
	existing, err := os.ReadFile(exclude)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if slices.Contains(strings.Split(string(existing), "\n"), ignoreWorkingModels) {
		return nil
	}
	if len(existing) > 0 && !strings.HasSuffix(string(existing), "\n") {
		existing = append(existing, '\n')
	}
	if err := os.MkdirAll(filepath.Dir(exclude), 0o755); err != nil {
		return err
	}
	return os.WriteFile(exclude, append(existing, ignoreWorkingModels+"\n"...), 0o644)
}
