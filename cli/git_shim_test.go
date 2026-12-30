package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-verification/verify"
)

func writeFakeGit(t *testing.T, dir, marker string, mode os.FileMode) string {
	t.Helper()
	p := filepath.Join(dir, "git")
	body := "#!/bin/sh\necho " + marker + "\n"
	if err := os.WriteFile(p, []byte(body), mode); err != nil {
		t.Fatalf("write fake git: %v", err)
	}
	return p
}

func TestGitShimPath(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		goos        string
		lookResult  string
		lookErr     error
		xcrunMode   string
		xcrunErr    error
		homeMode    string
		wantChanged bool
		wantXcrun   int
	}{
		{
			name:        "darwin usr bin git resolves real git",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "exec",
			homeMode:    "abs",
			wantChanged: true,
			wantXcrun:   1,
		},
		{
			name:        "darwin trims xcrun output",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "exec-space",
			homeMode:    "abs",
			wantChanged: true,
			wantXcrun:   1,
		},
		{
			name:        "darwin non-clean usr bin git",
			goos:        "darwin",
			lookResult:  "/usr/bin//git",
			xcrunMode:   "exec",
			homeMode:    "abs",
			wantChanged: true,
			wantXcrun:   1,
		},
		{
			name:        "linux unchanged",
			goos:        "linux",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "exec",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   0,
		},
		{
			name:        "darwin homebrew git earlier in PATH unchanged",
			goos:        "darwin",
			lookResult:  "/opt/homebrew/bin/git",
			xcrunMode:   "exec",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   0,
		},
		{
			name:        "darwin git missing from PATH unchanged",
			goos:        "darwin",
			lookErr:     exec.ErrNotFound,
			xcrunMode:   "exec",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   0,
		},
		{
			name:        "darwin xcrun unavailable unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunErr:    errors.New("xcrun not found"),
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   1,
		},
		{
			name:        "darwin xcrun returns shim unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "shim",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   1,
		},
		{
			name:        "darwin xcrun returns missing path unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "missing",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   1,
		},
		{
			name:        "darwin xcrun returns non-executable unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "noexec",
			homeMode:    "abs",
			wantChanged: false,
			wantXcrun:   1,
		},
		{
			name:        "darwin empty home unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "exec",
			homeMode:    "empty",
			wantChanged: false,
			wantXcrun:   0,
		},
		{
			name:        "darwin relative home unchanged",
			goos:        "darwin",
			lookResult:  "/usr/bin/git",
			xcrunMode:   "exec",
			homeMode:    "relative",
			wantChanged: false,
			wantXcrun:   0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			base := t.TempDir()
			homeDir := filepath.Join(base, "home")
			realDir := filepath.Join(base, "real")
			if err := os.MkdirAll(homeDir, 0o700); err != nil {
				t.Fatalf("mkdir home: %v", err)
			}
			if err := os.MkdirAll(realDir, 0o700); err != nil {
				t.Fatalf("mkdir real: %v", err)
			}
			noExecDir := filepath.Join(base, "noexec")
			if err := os.MkdirAll(noExecDir, 0o700); err != nil {
				t.Fatalf("mkdir noexec: %v", err)
			}
			realGit := writeFakeGit(t, realDir, "real-git-ok", 0o755)
			noExecGit := writeFakeGit(t, noExecDir, "no", 0o644)

			home := homeDir
			switch tc.homeMode {
			case "empty":
				home = ""
			case "relative":
				home = "relative/home"
			}

			origPath := "/usr/bin" + string(os.PathListSeparator) + "/bin"
			xcrunCalls := 0
			lookCalls := 0
			deps := gitShimDeps{
				goos:    tc.goos,
				pathEnv: origPath,
				homeDir: home,
				lookPath: func(name string) (string, error) {
					lookCalls++
					if name != "git" {
						return "", exec.ErrNotFound
					}
					return tc.lookResult, tc.lookErr
				},
				xcrunGit: func() (string, error) {
					xcrunCalls++
					if tc.xcrunErr != nil {
						return "", tc.xcrunErr
					}
					switch tc.xcrunMode {
					case "exec":
						return realGit, nil
					case "exec-space":
						return "  " + realGit + "\n", nil
					case "shim":
						return "/usr/bin/git", nil
					case "missing":
						return filepath.Join(base, "missing", "git"), nil
					case "noexec":
						return noExecGit, nil
					default:
						return "", errors.New("unexpected mode")
					}
				},
			}

			got := gitShimPath(deps)
			if xcrunCalls != tc.wantXcrun {
				t.Fatalf("xcrun calls got %d, want %d", xcrunCalls, tc.wantXcrun)
			}
			if tc.goos == "linux" && lookCalls != 0 {
				t.Fatalf("linux lookPath calls got %d, want 0", lookCalls)
			}
			if !tc.wantChanged {
				if got != origPath {
					t.Fatalf("PATH got %q, want unchanged %q", got, origPath)
				}
				if _, err := os.Stat(filepath.Join(homeDir, ".cache", "kogen", "git-shim")); !os.IsNotExist(err) {
					t.Fatalf("shim dir should not exist, stat err: %v", err)
				}
				return
			}

			parts := filepath.SplitList(got)
			if len(parts) != 3 {
				t.Fatalf("PATH parts got %v, want 3 entries", parts)
			}
			shimDir := parts[0]
			if parts[1] != "/usr/bin" || parts[2] != "/bin" {
				t.Fatalf("PATH tail got %v, want [/usr/bin /bin]", parts[1:])
			}
			link := filepath.Join(shimDir, "git")
			target, err := os.Readlink(link)
			if err != nil {
				t.Fatalf("readlink %s: %v", link, err)
			}
			if target != realGit {
				t.Fatalf("symlink target got %q, want %q", target, realGit)
			}
			cmd := exec.Command(link)
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("run shim git: %v", err)
			}
			if strings.TrimSpace(string(out)) != "real-git-ok" {
				t.Fatalf("shim git output got %q, want %q", strings.TrimSpace(string(out)), "real-git-ok")
			}

			nestedDeps := deps
			nestedDeps.pathEnv = got
			nestedDeps.lookPath = func(name string) (string, error) {
				return link, nil
			}
			nested := gitShimPath(nestedDeps)
			if nested != got {
				t.Fatalf("nested PATH got %q, want %q", nested, got)
			}
			if xcrunCalls != tc.wantXcrun {
				t.Fatalf("nested xcrun calls got %d, want %d", xcrunCalls, tc.wantXcrun)
			}
		})
	}
}

func TestGitShimDeterministicToolchainIdentity(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	homeDir := filepath.Join(base, "home")
	realDir := filepath.Join(base, "real")
	if err := os.MkdirAll(homeDir, 0o700); err != nil {
		t.Fatalf("mkdir home: %v", err)
	}
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatalf("mkdir real: %v", err)
	}
	realGit := writeFakeGit(t, realDir, "real", 0o755)
	origPath := filepath.Join(base, "usrbin")
	if err := os.MkdirAll(origPath, 0o700); err != nil {
		t.Fatalf("mkdir origPath: %v", err)
	}

	deps := gitShimDeps{
		goos:     "darwin",
		pathEnv:  origPath,
		homeDir:  homeDir,
		lookPath: func(string) (string, error) { return "/usr/bin/git", nil },
		xcrunGit: func() (string, error) { return realGit, nil },
	}

	firstPath := gitShimPath(deps)
	firstID := verify.ToolchainIdentity(map[string]string{"PATH": firstPath})

	shimDir := filepath.SplitList(firstPath)[0]
	firstInfo, err := os.Lstat(filepath.Join(shimDir, "git"))
	if err != nil {
		t.Fatalf("lstat first link: %v", err)
	}

	secondPath := gitShimPath(deps)
	secondID := verify.ToolchainIdentity(map[string]string{"PATH": secondPath})
	secondInfo, err := os.Lstat(filepath.Join(shimDir, "git"))
	if err != nil {
		t.Fatalf("lstat second link: %v", err)
	}

	if secondPath != firstPath {
		t.Fatalf("PATH got %q, want %q", secondPath, firstPath)
	}
	if secondID != firstID {
		t.Fatalf("ToolchainIdentity got %q, want %q", secondID, firstID)
	}
	if !secondInfo.ModTime().Equal(firstInfo.ModTime()) {
		t.Fatalf("symlink modtime changed: got %v, want %v", secondInfo.ModTime(), firstInfo.ModTime())
	}
}

func TestEnsureGitShimDirReplacesStaleSymlink(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	homeDir := filepath.Join(base, "home")
	realDir := filepath.Join(base, "real")
	if err := os.MkdirAll(realDir, 0o700); err != nil {
		t.Fatalf("mkdir real: %v", err)
	}
	realGit := writeFakeGit(t, realDir, "fresh", 0o755)
	dir, err := ensureGitShimDir(homeDir, realGit)
	if err != nil {
		t.Fatalf("first ensureGitShimDir: %v", err)
	}
	link := filepath.Join(dir, "git")
	if err := os.Remove(link); err != nil {
		t.Fatalf("remove link: %v", err)
	}
	if err := os.Symlink("/nonexistent/stale/git", link); err != nil {
		t.Fatalf("write stale symlink: %v", err)
	}
	dir2, err := ensureGitShimDir(homeDir, realGit)
	if err != nil {
		t.Fatalf("second ensureGitShimDir: %v", err)
	}
	if dir2 != dir {
		t.Fatalf("dir got %q, want %q", dir2, dir)
	}
	target, err := os.Readlink(link)
	if err != nil {
		t.Fatalf("readlink: %v", err)
	}
	if target != realGit {
		t.Fatalf("target got %q, want %q", target, realGit)
	}
}
