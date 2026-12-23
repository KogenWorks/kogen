package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// The steps compile this file into a private copy of the verification module only.
// STEP_LIMIT_FAULT selects the one fault of a run; without it the copy behaves as the module does.
// STEP_LIMIT_TRACE names a folder that holds a recording `sleep` and gets the file `trace`.

// faultTimeout is the limit a step really gets.
func faultTimeout(a *Attempt, step string) time.Duration {
	if dir := os.Getenv("STEP_LIMIT_TRACE"); dir != "" {
		f, err := os.OpenFile(filepath.Join(dir, "trace"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			panic(err)
		}
		fmt.Fprintf(f, "limit %s %g\n", step, a.timeout.Seconds())
		if err := f.Close(); err != nil {
			panic(err)
		}
	}
	if os.Getenv("STEP_LIMIT_FAULT") == "one limit is shared by all steps" {
		// Zero or less would mean no limit.
		return max(a.timeout-time.Since(a.started), time.Millisecond)
	}
	return a.timeout
}

// faultScript is the command a step really runs.
func faultScript(step, script string) string {
	if dir := os.Getenv("STEP_LIMIT_TRACE"); dir != "" {
		script = fmt.Sprintf("export PATH='%s':\"$PATH\" STEP_LIMIT_STEP='%s'\n%s", dir, step, script)
	}
	if os.Getenv("STEP_LIMIT_FAULT") == "a delayed step" && step == "setup-1" {
		script = "/bin/sleep 5\n" + script
	}
	return script
}
