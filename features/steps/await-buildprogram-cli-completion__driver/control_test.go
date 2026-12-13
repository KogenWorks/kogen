package buildprogram

import (
	"bytes"
	"context"
	"os/exec"
	"testing"
	"time"
)

func (e *env) oldCLI(bin string, args ...string) (int, string) {
	e.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append(args, "--project", e.root)...)
	cmd.Dir = e.root
	cmd.Env = isolatedEnv("HOME="+e.home, "KOGEN_PROVIDER_URL="+e.prov.srv.URL, "KOGEN_AUTH_URL="+e.prov.srv.URL)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		e.t.Fatalf("kogen %v: %v\n%s", args, err, errs.String())
	}
	return code, out.String()
}

func TestAwaitCLIControl(t *testing.T) {
	awaitExercise(t, (*env).oldCLI)
}
