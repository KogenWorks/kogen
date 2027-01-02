package buildprogram

import (
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
)

const (
	shapedSpec        = "spec/features/named.feature"
	shapedSpecContent = "Feature: Named\n"
)

func (e *env) approveShapedSpec() {
	e.t.Helper()
	e.write(shapedSpec, shapedSpecContent)
	intentPath := project.IntentMDPath(testSlug)
	e.write(intentPath, e.read(intentPath)+"\n## Specification\n\n`"+shapedSpec+"`\n")
	tree, err := e.gitRepo().Tree(e.head(), nil)
	if err != nil {
		e.t.Fatal(err)
	}
	cfg, err := project.LoadConfig(e.root)
	if err != nil {
		e.t.Fatal(err)
	}
	baseline, err := project.Baseline(e.root, testSlug, cfg)
	if err != nil {
		e.t.Fatal(err)
	}
	e.write(".kogen/local/readiness/"+testSlug+".json", jsonText(map[string]any{
		"sha256": project.Hash(e.root, baseline), "head": e.head(), "candidate_tree": tree,
	}))
	e.approve()
}

func TestBuildCommitsShapedSpecFiles(t *testing.T) {
	t.Parallel()
	bin := buildKogen(t)
	e := newEnv(t)
	e.approveShapedSpec()
	e.credentials()
	e.prov.then(landScript(e.prov)...)
	e.prov.then(prose("done"), submit(e.prov, "approve"))
	start := e.head()
	code, out := e.cli(bin, "intent", "build", testSlug)
	if code != 0 {
		t.Fatalf("got exit %d, want 0\n%s", code, out)
	}
	eq(t, "commits", e.commitsSince(start), "1")
	eq(t, "committed spec file", e.gitOut("show", "HEAD:"+shapedSpec), strings.TrimSpace(shapedSpecContent))
}

func TestBuildRefusesSpecFileChangedAfterApproval(t *testing.T) {
	t.Parallel()
	bin := buildKogen(t)
	e := newEnv(t)
	e.approveShapedSpec()
	e.credentials()
	e.write(shapedSpec, "Feature: Edited\n")
	start := e.head()
	code, out := e.cli(bin, "intent", "build", testSlug)
	eq(t, "exit", code, 1)
	contains(t, "stdout", out, "intent/changed_since_approval")
	contains(t, "stdout", out, shapedSpec)
	contains(t, "stdout", out, "kogen intent approve "+testSlug)
	eq(t, "head", e.head(), start)
	eq(t, "runs", len(e.runIDs()), 0)
	eq(t, "provider requests", e.prov.count(), 0)
}
