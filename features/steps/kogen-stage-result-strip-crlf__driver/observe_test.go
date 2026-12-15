package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcceptanceStageResultLineEndings(t *testing.T) {
	var fixture struct {
		Next, Card string
		Endings    []string
		Cases      []struct {
			Name, Terminal, Commit, Later string
			Exit                          int
		}
	}
	if err := json.Unmarshal([]byte(os.Getenv("KOGEN_CRLF_FIXTURE")), &fixture); err != nil {
		t.Fatal(err)
	}
	results := map[string]json.RawMessage{}
	for _, ending := range fixture.Endings {
		for _, c := range fixture.Cases {
			key := c.Name + "/" + ending
			t.Run(key, func(t *testing.T) {
				project := t.TempDir()
				const slug = "goose-labels-go"
				if c.Commit != "" {
					dir := filepath.Join(project, ".kogen", "local", "runs", "1a2b3c4d")
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(filepath.Join(dir, "result.json"), []byte(`{"commit":"`+c.Commit+`"}`), 0o644); err != nil {
						t.Fatal(err)
					}
				}
				withResult(&invocation{command: "build", slug: slug}, project, func() int {
					out := seenWriter{io.Discard}
					lines := []string{fixture.Next, "SHA-256: " + fixture.Card, c.Terminal}
					if c.Later != "" {
						lines = append(lines, c.Later)
					}
					var text string
					switch ending {
					case "CRLF":
						text = strings.Join(lines, "\r\n") + "\r\n"
					case "LF":
						text = strings.Join(lines, "\n") + "\n"
					case "unterminated":
						text = strings.Join(lines, "\n")
					default:
						t.Fatalf("unexpected fixture ending %q", ending)
					}
					if _, err := io.WriteString(out, text); err != nil {
						t.Fatal(err)
					}
					return c.Exit
				})
				raw, err := os.ReadFile(filepath.Join(project, ".kogen", "local", "results", slug, "build.json"))
				if err != nil {
					t.Fatal(err)
				}
				results[key] = raw
			})
		}
	}
	data, err := json.Marshal(results)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(os.Getenv("KOGEN_CRLF_RESULTS"), data, 0o600); err != nil {
		t.Fatal(err)
	}
}
