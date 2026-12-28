package main

import (
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestHelpDispatchDoesNotLocateRuntime(t *testing.T) {
	for path := range helpPages {
		for _, flag := range []string{"--help", "-h"} {
			args := append(strings.Fields(path), flag)
			if code := run(args, func() (string, error) { t.Fatalf("runtime lookup for %v", args); return "", nil }); code != 0 {
				t.Fatalf("%v: exit %d", args, code)
			}
			for _, flags := range [][]string{{flag, "--not-a-kogen-option"}, {"--not-a-kogen-option", flag}} {
				args = append(strings.Fields(path), flags...)
				if code := run(args, func() (string, error) { t.Fatalf("runtime lookup for %v", args); return "", nil }); code != 2 {
					t.Fatalf("%v: exit %d", args, code)
				}
			}
		}
	}
}

func TestGenerateHelpUnknownOptionReturnsJSON(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"unknown after --help", []string{"generate", "--help", "--not-a-kogen-option"}},
		{"unknown before --help", []string{"generate", "--not-a-kogen-option", "--help"}},
		{"short option with -h", []string{"generate", "-m", "x", "-h"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			if err != nil {
				t.Fatal(err)
			}
			orig := os.Stdout
			os.Stdout = w
			code := run(tc.args, func() (string, error) { t.Fatalf("runtime lookup for %v", tc.args); return "", nil })
			w.Close()
			os.Stdout = orig
			out, err := io.ReadAll(r)
			r.Close()
			if err != nil {
				t.Fatal(err)
			}
			if code != 2 {
				t.Fatalf("got exit %d, want 2 (stdout: %q)", code, string(out))
			}
			var got struct {
				Exit  int     `json:"exit"`
				Path  *string `json:"path"`
				Error *string `json:"error"`
			}
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatalf("stdout is not valid JSON: %v (stdout: %q)", err, string(out))
			}
			if got.Exit != 2 || got.Path != nil || got.Error == nil || *got.Error != generateUsage {
				t.Fatalf("got %+v, want exit=2 path=nil error=%q (stdout: %q)", got, generateUsage, string(out))
			}
		})
	}
}

func TestHelpBooleanOptionsDoNotLocateRuntime(t *testing.T) {
	for _, tc := range []struct {
		name   string
		path   string
		option string
		code   int
	}{
		{"json assigned", "intent list", "--json=1", 2},
		{"json empty", "intent list", "--json=", 2},
		{"json bare", "intent list", "--json", 0},
		{"lineage assigned", "intent usage", "--lineage=1", 2},
		{"lineage empty", "intent usage", "--lineage=", 2},
		{"lineage bare", "intent usage", "--lineage", 0},
	} {
		for _, flag := range []string{"--help", "-h"} {
			for _, after := range []bool{false, true} {
				t.Run(tc.name+"/"+flag+map[bool]string{false: "/before", true: "/after"}[after], func(t *testing.T) {
					args := strings.Fields(tc.path)
					if after {
						args = append(args, flag, tc.option)
					} else {
						args = append(args, tc.option, flag)
					}
					if got := run(args, func() (string, error) { t.Fatalf("runtime lookup for %v", args); return "", nil }); got != tc.code {
						t.Fatalf("%v: exit %d; expected %d", args, got, tc.code)
					}
				})
			}
		}
	}
}

func TestHelpPreservesOptionTerminator(t *testing.T) {
	inv, page, err := parse([]string{"intent", "shape", "feature", "--", "--help"})
	if err != nil || page != "" || inv == nil || inv.file != "--help" {
		t.Fatalf("terminator: %+v %q %v", inv, page, err)
	}
}

func TestHelpDoesNotHideUnknownSubcommand(t *testing.T) {
	for _, group := range []string{"intent", "provider", "completion"} {
		for _, flag := range []string{"--help", "-h"} {
			args := []string{group, "nonsense", flag}
			if code := run(args, func() (string, error) { t.Fatalf("runtime lookup for %v", args); return "", nil }); code != 2 {
				t.Fatalf("%v: exit %d", args, code)
			}
		}
	}
}

func TestHelpDocumentsNonzeroWorkflowExits(t *testing.T) {
	for _, path := range []string{"init", "intent shape", "intent approve", "intent build", "provider login"} {
		text := commandHelp(path)
		for _, code := range []string{"4 provider", "5 refusal"} {
			if !strings.Contains(text, code) {
				t.Fatalf("%s: missing %s", path, code)
			}
		}
	}
}

func TestHelpDocumentsWhichRequestNeedsModel(t *testing.T) {
	text := commandHelp("intent shape")
	for _, want := range []string{"every other request is shaped by the model", "scripts/screen", "protected or earlier-Intent path"} {
		if !strings.Contains(text, want) {
			t.Errorf("got page %q, want it to state %q", text, want)
		}
	}
}
