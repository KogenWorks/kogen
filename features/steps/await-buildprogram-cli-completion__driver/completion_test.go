package buildprogram

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

const awaitChild = `#!/bin/sh
echo "cwd=$(pwd -P)"
echo "home=$HOME"
echo "provider=$KOGEN_PROVIDER_URL"
echo "auth=$KOGEN_AUTH_URL"
echo "git=$GIT_CONFIG_GLOBAL $GIT_CONFIG_NOSYSTEM ${GIT_DIR-unset}"
echo "args=$*"
echo "to-stderr" >&2
sleep 1
echo "finished"
exit 3
`

func awaitExercise(t *testing.T, run func(e *env, bin string, args ...string) (int, string)) {
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "foreign"))
	e := newEnv(t)
	bin := filepath.Join(t.TempDir(), "child")
	writeFile(t, bin, awaitChild, 0o755)
	start := time.Now()
	code, out := run(e, bin, "intent", "build", "slug")
	want := fmt.Sprintf("cwd=%s\nhome=%s\nprovider=%s\nauth=%s\ngit=/dev/null 1 unset\nargs=intent build slug --project %s\nfinished\n",
		e.root, e.home, e.prov.srv.URL, e.prov.srv.URL, e.root)
	if code != 3 {
		t.Fatalf("exit %d, want 3\n%s", code, out)
	}
	if out != want {
		t.Fatalf("stdout %q, want %q", out, want)
	}
	if time.Since(start) < 900*time.Millisecond {
		t.Fatalf("returned after %v, before the child finished", time.Since(start))
	}
}

func TestAwaitCLICompletion(t *testing.T) {
	awaitExercise(t, (*env).cli)
}

func TestAwaitCLILaunchError(t *testing.T) {
	e := newEnv(t)
	code, _ := e.cli(filepath.Join(t.TempDir(), "missing"), "intent", "build", "slug")
	t.Fatalf("launch error returned as exit %d", code)
}
