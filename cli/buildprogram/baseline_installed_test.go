package buildprogram

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"kogen/internal/testrelease"
)

// Catches per-base baseline reuse that breaks on the installed binary.
func TestBaselinePerBaseInstalled(t *testing.T) {
	t.Parallel()
	source, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	baselineInstalledFrom(t, testrelease.Shared(t, source).Archive)
}

func baselineInstalledCLI(e *env, tools, bin string, args ...string) (int, string) {
	e.t.Helper()
	cmd := exec.Command(bin, append(args, "--project", e.root)...)
	cmd.Dir = e.root
	cmd.Env = isolatedEnv("HOME="+e.home, "KOGEN_PROVIDER_URL="+e.prov.srv.URL, "KOGEN_AUTH_URL="+e.prov.srv.URL, "PATH="+tools)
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

func baselineInstalledFrom(t *testing.T, archive string) {
	tools := t.TempDir()
	for _, name := range []string{"git", "sh", "grep", "cp"} {
		path, err := exec.LookPath(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	unpack := t.TempDir()
	cmd := exec.Command("tar", "-xzf", archive, "-C", unpack)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("unpack: %v %s", err, out)
	}
	entries, err := os.ReadDir(unpack)
	if err != nil || len(entries) != 1 {
		t.Fatalf("archive contents: %v %v", entries, err)
	}
	prefix := filepath.Join(t.TempDir(), "install")
	cmd = exec.Command("sh", filepath.Join(unpack, entries[0].Name(), "install.sh"), "--prefix", prefix)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("install: %v %s", err, out)
	}
	bin := filepath.Join(prefix, "bin", "kogen")
	e := newEnv(t, func(c *project.Config) { c.Checks = []project.Check{{Name: "closed", Run: ":"}} })
	e.credentials()
	e.run("git", "add", project.IntentMDPath(testSlug), project.FeaturePath(testSlug), stepsFile)
	e.run("git", "commit", "-qm", "approved fixture")
	base := e.head()
	main := e.root
	var logs [][]map[string]any
	var firstLog string
	for i := 0; i < 3; i++ {
		root := filepath.Join(t.TempDir(), "tree")
		revision := base
		if i == 2 {
			e.root = main
			e.write("app.txt", "baseline!\n")
			e.run("git", "add", "app.txt")
			e.run("git", "commit", "-qm", "one byte")
			revision = e.head()
		}
		e.root = main
		e.run("git", "worktree", "add", "-q", "-b", fmtBranch(i), root, revision)
		e.root = root
		code, card := baselineInstalledCLI(e, tools, bin, "intent", "approve", testSlug)
		hash := regexp.MustCompile(`\b[0-9a-f]{64}\b`).FindString(card)
		if code != 5 || hash == "" {
			t.Fatalf("card %d: %s", code, card)
		}
		code, approval := baselineInstalledCLI(e, tools, bin, "intent", "approve", testSlug, hash)
		if code != 0 {
			t.Fatalf("approval %d: %s", code, approval)
		}
		e.prov.then(landScript(e.prov)...)
		e.prov.then(submit(e.prov, "approve"))
		for _, ledger := range []string{
			filepath.Join(e.home, ".kogen", "check-ledger"),
			filepath.Join(e.home, ".cache", "kogen", "check-ledger"),
		} {
			if err := os.RemoveAll(ledger); err != nil {
				t.Fatal(err)
			}
		}
		code, buildOut := baselineInstalledCLI(e, tools, bin, "intent", "build", testSlug)
		if code != 0 {
			t.Fatalf("build %d: %s", code, buildOut)
		}
		id := e.onlyRun()
		if i == 0 {
			firstLog = filepath.Join(root, ".kogen/local/runs", id, "log.jsonl")
		}
		logs = append(logs, e.events(id))
	}
	first, second, third := logs[0], logs[1], logs[2]
	baselineCommands := func(events []map[string]any) int {
		n := 0
		for _, event := range events {
			if event["event"] == "command" && event["name"] == "closed" && event["before_change"] == true {
				n++
			}
		}
		return n
	}
	if baselineCommands(first) != 1 || len(eventsNamed(first, "baseline_reuse_receipt")) != 0 {
		t.Fatalf("first events: %v", first)
	}
	hits := eventsNamed(second, "baseline_reuse_receipt")
	if baselineCommands(second) != 0 || len(hits) != 1 || hits[0]["name"] != "closed" || hits[0]["receipt"] != firstLog || hits[0]["reuse_sha256"] == nil || hits[0]["reuse_sha256"] == "" {
		t.Fatalf("second events: %v", second)
	}
	if baselineCommands(third) != 1 || len(eventsNamed(third, "baseline_reuse_receipt")) != 0 {
		t.Fatalf("third events: %v", third)
	}
}

func fmtBranch(i int) string { return []string{"trial-one", "trial-two", "trial-three"}[i] }

// Catches packaging or an installed workflow that writes into the source checkout, or a release
// that does not carry the current uncommitted source.
func TestBaselinePackagingIsolation(t *testing.T) {
	source, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	release := testrelease.Shared(t, source)
	defer release.CheckCheckout(t)
	baselineInstalledFrom(t, release.Archive)
}
