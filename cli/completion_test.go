package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestZshDynamicWiring(t *testing.T) {
	zsh, e := exec.LookPath("zsh")
	if e != nil {
		t.Fatal("Zsh is required for completion integration")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "_kogen")
	if e = os.WriteFile(file, []byte(zshCompletion), 0600); e != nil {
		t.Fatal(e)
	}
	// Use real Zsh evaluation and the real completion function. Capture compadd at
	// its public boundary; emulate the candidate process to check project forwarding.
	script := `compdef() { :; }
 _files() { :; }
 _directories() { print directory; }
 compadd() { if [[ $1 == -a ]]; then print -l -- "${(@P)2}"; else print -l -- "$@"; fi; }
 kogen() { print -r -- "$*" >&2; print 'fixture\tdescription'; }
 source "$1"
 words=(kogen); CURRENT=2; PREFIX=''; _kogen
 words=(kogen intent build --project '/selected checkout' fi); CURRENT=6; PREFIX=fi; _kogen
 words=(kogen intent build --project='/selected checkout' fi); CURRENT=5; PREFIX=fi; _kogen
 words=(kogen provider login ''); CURRENT=4; PREFIX=''; _kogen
 words=(kogen context --j); CURRENT=3; PREFIX=--j; _kogen
 words=(kogen context --project ''); CURRENT=4; PREFIX=''; _kogen
 words=(kogen intent re); CURRENT=3; PREFIX=re; _kogen
 words=(kogen intent shape --r); CURRENT=4; PREFIX=--r; _kogen
 words=(kogen intent check-request --j); CURRENT=4; PREFIX=--j; _kogen
 words=(kogen intent resume-corrected ''); CURRENT=4; PREFIX=''; _kogen
 `
	cmd := exec.Command(zsh, "-f", "-c", script, "fixture", file)
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatalf("%s: %v", out, e)
	}
	for _, want := range []string{"chatgpt", "anthropic", "claude-code", "context", "fixture", "--json", "directory", "__complete build --project /selected checkout", "resume-corrected", "__complete resume-corrected", "--revise"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("missing %q in %s", want, out)
		}
	}
	for _, line := range strings.Split(string(out), "\n") {
		if line == "refine" {
			t.Fatalf("standalone refine appeared in completion: %s", out)
		}
		if line == "supergrok" || line == "openai-compatible" || line == "messages-compatible" {
			t.Fatalf("removed provider %q appeared in completion: %s", line, out)
		}
	}
	// check-request: offered beside shape, with its own options and files for its argument.
	script = `compdef() { :; }
 _files() { print files; }
 compadd() { print -l -- "$@"; }
 source "$1"
 words=(kogen intent ''); CURRENT=3; PREFIX=''; _kogen
 print '==options'; words=(kogen intent check-request --); CURRENT=4; PREFIX=--; _kogen
 print '==argument'; words=(kogen intent check-request --json ''); CURRENT=5; PREFIX=''; _kogen
 print '==after'; words=(kogen intent check-request request.md ''); CURRENT=5; PREFIX=''; _kogen
 `
	out, e = exec.Command(zsh, "-f", "-c", script, "fixture", file).CombinedOutput()
	if e != nil {
		t.Fatalf("%s: %v", out, e)
	}
	commands, rest, _ := strings.Cut(string(out), "==options\n")
	if !strings.Contains(commands, "shape\ncheck-request\n") {
		t.Fatalf("check-request is not offered beside shape: %q", commands)
	}
	if want := "--\n--project\n--help\n--json\n==argument\nfiles\n==after\n"; rest != want {
		t.Fatalf("check-request completion = %q, want %q", rest, want)
	}
}

func TestCompletionHistoryTrap(t *testing.T) {
	c := factProject(t)
	root := c["root"].(string)
	for _, p := range []string{"runs", "shaping", "refinements"} {
		if e := os.Mkdir(filepath.Join(root, ".kogen/local", p), 0000); e != nil {
			t.Fatal(e)
		}
	}
	// The completion entry point only consumes its fixed catalog, not history.
	handled, code := localRead([]string{"__complete", "build", "--project", root})
	if !handled || code != 0 {
		t.Fatal(handled, code)
	}
}
