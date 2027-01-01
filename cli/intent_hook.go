package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const keepIntentsOutHook = `#!/bin/sh
case "$GIT_REFLOG_ACTION" in kogen-commit-*) exit 0 ;; esac
exec git reset -q -- .kogen/intents
`

func installIntentsHook(repo string, warnings io.Writer) error {
	hooksPath := exec.Command("git", "config", "--get", "core.hooksPath")
	hooksPath.Dir = repo
	configured, err := hooksPath.Output()
	var exit *exec.ExitError
	if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
		return fmt.Errorf("reading git core.hooksPath: %w", err)
	}
	if err == nil {
		warnIntentsUnprotected(warnings, "core.hooksPath is set to "+strings.TrimSpace(string(configured)))
		return nil
	}
	gitPath := exec.Command("git", "rev-parse", "--path-format=absolute", "--git-path", "hooks/pre-commit")
	gitPath.Dir = repo
	out, err := gitPath.Output()
	if err != nil {
		return fmt.Errorf("locating the git pre-commit hook: %w", err)
	}
	hook := strings.TrimSuffix(string(out), "\n")
	info, err := os.Lstat(hook)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
			return err
		}
		return os.WriteFile(hook, []byte(keepIntentsOutHook), 0o755)
	}
	if err != nil {
		return err
	}
	if info.Mode().IsRegular() {
		existing, err := os.ReadFile(hook)
		if err != nil {
			return err
		}
		if string(existing) == keepIntentsOutHook {
			return nil
		}
	}
	warnIntentsUnprotected(warnings, hook+" already exists")
	return nil
}

func warnIntentsUnprotected(warnings io.Writer, reason string) {
	fmt.Fprintf(warnings, "kogen: %s, so no hook was added to keep .kogen/intents/ out of commits; add `git reset -q -- .kogen/intents` to your pre-commit hook\n", reason)
}
