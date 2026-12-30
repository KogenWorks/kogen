package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const macOSGitShim = "/usr/bin/git"

type gitShimDeps struct {
	goos     string
	pathEnv  string
	homeDir  string
	lookPath func(string) (string, error)
	xcrunGit func() (string, error)
}

func defaultGitShimDeps() gitShimDeps {
	home, _ := os.UserHomeDir()
	return gitShimDeps{
		goos:     runtime.GOOS,
		pathEnv:  os.Getenv("PATH"),
		homeDir:  home,
		lookPath: exec.LookPath,
		xcrunGit: func() (string, error) {
			out, err := exec.Command("xcrun", "-f", "git").Output()
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(string(out)), nil
		},
	}
}

func prepareGitShim() {
	deps := defaultGitShimDeps()
	next := gitShimPath(deps)
	if next != deps.pathEnv {
		_ = os.Setenv("PATH", next)
	}
}

func gitShimPath(deps gitShimDeps) string {
	if deps.goos != "darwin" {
		return deps.pathEnv
	}
	if deps.pathEnv == "" || deps.homeDir == "" || !filepath.IsAbs(deps.homeDir) {
		return deps.pathEnv
	}
	found, err := deps.lookPath("git")
	if err != nil || filepath.Clean(found) != macOSGitShim {
		return deps.pathEnv
	}
	realGit, err := deps.xcrunGit()
	if err != nil {
		return deps.pathEnv
	}
	realGit = strings.TrimSpace(realGit)
	if !filepath.IsAbs(realGit) || filepath.Clean(realGit) == macOSGitShim {
		return deps.pathEnv
	}
	st, err := os.Stat(realGit)
	if err != nil || st.IsDir() || st.Mode()&0o111 == 0 {
		return deps.pathEnv
	}
	dir, err := ensureGitShimDir(deps.homeDir, realGit)
	if err != nil {
		return deps.pathEnv
	}
	return dir + string(os.PathListSeparator) + deps.pathEnv
}

func ensureGitShimDir(homeDir, realGit string) (string, error) {
	sum := sha256.Sum256([]byte(realGit))
	dir := filepath.Join(homeDir, ".cache", "kogen", "git-shim", hex.EncodeToString(sum[:8]))
	link := filepath.Join(dir, "git")
	if target, err := os.Readlink(link); err == nil && target == realGit {
		return dir, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".tmp-%d-%d", os.Getpid(), time.Now().UnixNano()))
	if err := os.Symlink(realGit, tmp); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, link); err != nil {
		_ = os.Remove(tmp)
		if target, rerr := os.Readlink(link); rerr == nil && target == realGit {
			return dir, nil
		}
		return "", err
	}
	return dir, nil
}
