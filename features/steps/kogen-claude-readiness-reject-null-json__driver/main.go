package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/KogenAI/kogen-executor/executor/claudecode"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-verification/verify"
	"kogen/readiness"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func write(path string, data []byte, mode os.FileMode) {
	must(os.MkdirAll(filepath.Dir(path), 0o700))
	must(os.WriteFile(path, data, mode))
}

func main() {
	if _, supported := claudecode.Supported(); !supported {
		panic("fixture requires a supported Claude Code platform")
	}
	body, err := io.ReadAll(os.Stdin)
	must(err)
	base, err := os.MkdirTemp("", "claude-auth-status-")
	must(err)
	defer os.RemoveAll(base)
	root, home := filepath.Join(base, "project"), filepath.Join(base, "home")
	write(filepath.Join(root, ".kogen/project.yaml"), []byte("version: 1\n"), 0o600)
	write(filepath.Join(root, ".kogen/models.yaml"), []byte(`models:
  shape: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}
  build: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}
  review: {executor: claude-code, model: claude-sonnet-5-5, effort: medium}
`), 0o600)
	runtime := claudecode.RuntimePath(home)
	write(runtime+".status", body, 0o600)
	write(runtime, []byte(fmt.Sprintf(`#!/bin/sh
set -eu
case "$#:$*" in
  '1:--version') echo '%s (Claude Code)' ;;
  '3:auth status --json') : > "$0.probed"; cat "$0.status" ;;
  *) exit 99 ;;
esac
`, claudecode.Version)), 0o700)
	must(os.Setenv(claudecode.SeamEnv, "http://127.0.0.1:1"))
	env := append(os.Environ(), "GIT_CEILING_DIRECTORIES="+base, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	checks := readiness.Run(sys.NewWith(env, root), readiness.Input{Project: root, Home: home, Tools: verify.Tools{Node: "/bin/true"}})
	_, err = os.Stat(runtime + ".probed")
	must(err)
	var models []readiness.Check
	for _, check := range checks {
		if check.Check == "models" {
			models = append(models, check)
		}
	}
	if len(models) != 1 {
		panic(fmt.Sprintf("models check count: got %d, want 1", len(models)))
	}
	fmt.Print(readiness.Text(models))
}
