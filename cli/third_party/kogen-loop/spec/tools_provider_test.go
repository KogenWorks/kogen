//go:build spec

package spec_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/KogenAI/kogen-loop/api"
	"github.com/KogenAI/kogen-loop/loop"
	"github.com/KogenAI/kogen-loop/provider"
	"github.com/KogenAI/kogen-loop/sys"
	"github.com/KogenAI/kogen-loop/tools"
)

func registerToolsAndProviderSteps() []*stepDef {
	return []*stepDef{
		step(`an isolated tools workspace`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {}),
		step(`an isolated tools Git repository`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			initGitRepo(t, w.root)
		}),
		step(`an isolated provider workspace`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {}),

		step(`I exercise read_file containment, symlinks, binary and empty files, line arguments, notices, and the 4 MiB limit`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			outsideDir := t.TempDir()
			outsideFile := filepath.Join(outsideDir, "secret.txt")
			_ = os.WriteFile(outsideFile, []byte("SECRET-OUTSIDE-BYTES"), 0o644)
			root := filepath.Join(outsideDir, "repo")
			_ = os.MkdirAll(filepath.Join(root, "sub"), 0o755)
			_ = os.WriteFile(filepath.Join(root, "in.txt"), []byte("one\ntwo\nthree\n"), 0o644)
			_ = os.Symlink(outsideFile, filepath.Join(root, "escape-link"))
			_ = os.Symlink(filepath.Join(root, "in.txt"), filepath.Join(root, "good-link"))
			_ = os.WriteFile(filepath.Join(root, "nul.bin"), []byte("ab\x00cd"), 0o644)
			_ = os.WriteFile(filepath.Join(root, "badutf8.bin"), []byte{0xff, 0xfe, 0x61}, 0o644)
			_ = os.WriteFile(filepath.Join(root, "empty.txt"), nil, 0o644)
			exactPath := filepath.Join(root, "exact4m.txt")
			_ = os.WriteFile(exactPath, bytes.Repeat([]byte("a"), 4_194_304), 0o644)
			bigPath := filepath.Join(root, "oversized.txt")
			bf, _ := os.OpenFile(bigPath, os.O_CREATE|os.O_WRONLY, 0o644)
			_ = bf.Truncate(4_194_305)
			_ = bf.Close()

			tl := &tools.Tools{Root: root, Session: w.isolatedSession(root), Enabled: []string{tools.ReadFileTool}}
			var containErr error
			for _, p := range []string{"~", "~/secret.txt", outsideFile, "../secret.txt", "escape-link"} {
				c, err := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": p})
				if err != nil || c.ErrorKind != api.ToolErrorOutsideRoot || strings.Contains(c.Text, "SECRET-OUTSIDE-BYTES") {
					containErr = fmt.Errorf("path %q: err=%v kind=%q text=%q", p, err, c.ErrorKind, c.Text)
					break
				}
			}
			if good, err := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "good-link"}); err != nil || good.ErrorKind != "" || good.Text != "1\tone\n2\ttwo\n3\tthree" {
				containErr = fmt.Errorf("in-root symlink failed: err=%v c=%+v", err, good)
			}
			w.record("tol1-contain", containErr)

			var binErr error
			for _, p := range []string{"nul.bin", "badutf8.bin"} {
				c, err := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": p})
				if err != nil || c.ErrorKind != "" || c.MalformedClass != "" || c.Text == "" || strings.Contains(c.Text, "\n") || strings.HasPrefix(c.Text, "1\t") || strings.Contains(c.Text, "ab\x00cd") {
					binErr = fmt.Errorf("binary %s: err=%v c=%+v", p, err, c)
					break
				}
			}
			em, err := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "empty.txt", "start_line": 10, "end_line": 20})
			if err != nil || em.ErrorKind != "" || em.MalformedClass != "" || em.Text != tools.EmptyFileText {
				binErr = fmt.Errorf("empty file: err=%v c=%+v", err, em)
			}
			w.record("tol1-bin", binErr)

			var classErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": ""}); c.MalformedClass != api.MalformedMissingArgument {
				classErr = fmt.Errorf("empty path class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "in.txt", "start_line": "1"}); c.MalformedClass != api.MalformedWrongArgumentType {
				classErr = fmt.Errorf("string start_line class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "in.txt", "start_line": 0}); c.MalformedClass != api.MalformedWrongArgumentType {
				classErr = fmt.Errorf("zero start_line class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "in.txt", "start_line": 3, "end_line": 1}); c.MalformedClass != api.MalformedConflictingArguments {
				classErr = fmt.Errorf("end<start class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "missing.txt"}); c.ErrorKind != api.ToolErrorNotFound {
				classErr = fmt.Errorf("missing kind=%q", c.ErrorKind)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "sub"}); c.ErrorKind != api.ToolErrorIsFolder {
				classErr = fmt.Errorf("folder kind=%q", c.ErrorKind)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "exact4m.txt"}); c.ErrorKind != "" || c.MalformedClass != "" || !strings.HasPrefix(c.Text, "1\t") {
				classErr = fmt.Errorf("exact 4 MiB failed: kind=%q class=%q", c.ErrorKind, c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "oversized.txt"}); c.ErrorKind != api.ToolErrorFile || !strings.Contains(c.Text, "4194304") {
				classErr = fmt.Errorf("oversized kind=%q text=%q", c.ErrorKind, c.Text)
			}
			w.record("tol1-class", classErr)

			var noticeErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "in.txt", "start_line": 5}); c.ErrorKind != "" || c.Text != "(start_line 5 is past the end of in.txt; line count: 3)" {
				noticeErr = fmt.Errorf("start past end: %+v", c)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReadFileTool, map[string]any{"path": "in.txt", "start_line": 2, "end_line": 4}); c.ErrorKind != "" || c.Text != "2\ttwo\n3\tthree\n(end_line 4 is past the end of in.txt; line count: 3)" {
				noticeErr = fmt.Errorf("end past end: %+v", c)
			}
			w.record("tol1-notice", noticeErr)
		}),
		step(`escaping paths and symlinks fail with outside_root without leaking bytes while in-root symlinks succeed`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol1-contain")
		}),
		step(`binary files return the binary notice without an error kind and empty files return \(empty file\)`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol1-bin")
		}),
		step(`malformed arguments, missing files, directories, and >4194304-byte files return exact classifications`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol1-class")
		}),
		step(`start_line and end_line past EOF return the documented past-end notices`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol1-notice")
		}),

		step(`I exercise write_file creation, mode-preserving replacement, empty paths, folders, and protected paths via direct, symlink, and dangling link targets`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			_ = os.WriteFile(filepath.Join(w.root, "guard.txt"), []byte("keep-me"), 0o644)
			_ = os.Symlink(filepath.Join(w.root, "guard.txt"), filepath.Join(w.root, "alias-guard"))
			_ = os.Symlink(filepath.Join(w.root, "uncreated-dir", "guard2.txt"), filepath.Join(w.root, "dangling-guard"))
			tl := &tools.Tools{
				Root:      w.root,
				Session:   w.isolatedSession(w.root),
				Enabled:   []string{tools.WriteFileTool},
				Protected: []string{"guard.txt", "uncreated-dir/guard2.txt"},
			}
			var okErr error
			c1, _ := tl.RunClassified(context.Background(), tools.WriteFileTool, map[string]any{"path": "sub/new.txt", "content": "hello"})
			if c1.Text != "ok: created sub/new.txt (5 bytes)" {
				okErr = fmt.Errorf("create text=%q", c1.Text)
			}
			targetPath := filepath.Join(w.root, "sub", "new.txt")
			_ = os.Chmod(targetPath, 0o640)
			c2, _ := tl.RunClassified(context.Background(), tools.WriteFileTool, map[string]any{"path": "sub/new.txt", "content": "updated"})
			st, _ := os.Stat(targetPath)
			if c2.Text != "ok: replaced sub/new.txt (7 bytes)" || st == nil || st.Mode().Perm() != 0o640 {
				okErr = fmt.Errorf("replace text=%q mode=%v", c2.Text, st)
			}
			w.record("tol2-write-ok", okErr)

			var refErr error
			if c, _ := tl.RunClassified(context.Background(), tools.WriteFileTool, map[string]any{"path": "", "content": "x"}); c.ErrorKind != api.ToolErrorFile {
				refErr = fmt.Errorf("empty path kind=%q", c.ErrorKind)
			} else if c, _ := tl.RunClassified(context.Background(), tools.WriteFileTool, map[string]any{"path": "sub", "content": "x"}); c.ErrorKind != api.ToolErrorIsFolder {
				refErr = fmt.Errorf("folder kind=%q", c.ErrorKind)
			} else {
				for _, p := range []string{"guard.txt", "alias-guard", "dangling-guard", "uncreated-dir/guard2.txt"} {
					c, _ := tl.RunClassified(context.Background(), tools.WriteFileTool, map[string]any{"path": p, "content": "hacked"})
					if c.ErrorKind != api.ToolErrorProtected {
						refErr = fmt.Errorf("protected %q kind=%q text=%q", p, c.ErrorKind, c.Text)
						break
					}
				}
				if data, _ := os.ReadFile(filepath.Join(w.root, "guard.txt")); string(data) != "keep-me" {
					refErr = fmt.Errorf("guard.txt altered: %q", data)
				} else if _, err := os.Stat(filepath.Join(w.root, "uncreated-dir")); !os.IsNotExist(err) {
					refErr = errors.New("protected write created uncreated-dir")
				}
			}
			w.record("tol2-write-refuse", refErr)
		}),
		step(`write_file reports created and replaced byte counts and preserves permissions on replacement`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol2-write-ok")
		}),
		step(`empty paths, directories, and direct or symlinked protected paths are refused without creating directories or changing bytes`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol2-write-refuse")
		}),

		step(`I exercise replace_text success, empty old_text precedence, missing and binary files, identical text, ambiguity, and CRLF or whitespace misses`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			_ = os.WriteFile(filepath.Join(w.root, "doc.txt"), []byte("line1\nold\nline3\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "bin.dat"), []byte("a\x00b"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "dup.txt"), []byte("x\nx\nx\nx\nx\nx\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "crlf.txt"), []byte("head\r\nalpha\r\nbeta\r\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "trim.txt"), []byte("head\ntarget\ntail\n"), 0o644)
			tl := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Enabled: []string{tools.ReplaceTextTool}}

			cOk, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "doc.txt", "old_text": "old", "new_text": "new"})
			dataOk, _ := os.ReadFile(filepath.Join(w.root, "doc.txt"))
			var okErr error
			if cOk.ErrorKind != "" || cOk.Text != "ok: replaced 1 occurrence at line 2; file now has 3 lines" || string(dataOk) != "line1\nnew\nline3\n" {
				okErr = fmt.Errorf("replace ok=%+v data=%q", cOk, dataOk)
			}
			w.record("tol2-rep-ok", okErr)

			var checkErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "no-such-file.txt", "old_text": "", "new_text": "x"}); c.ErrorKind != api.ToolErrorFile {
				checkErr = fmt.Errorf("empty old_text precedence failed: %+v", c)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "no-such-file.txt", "old_text": "a", "new_text": "b"}); c.ErrorKind != api.ToolErrorNotFound {
				checkErr = fmt.Errorf("missing file kind=%q", c.ErrorKind)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "bin.dat", "old_text": "a", "new_text": "y"}); c.ErrorKind != api.ToolErrorFile {
				checkErr = fmt.Errorf("binary replace failed: %+v", c)
			} else if bdata, _ := os.ReadFile(filepath.Join(w.root, "bin.dat")); !bytes.Equal(bdata, []byte("a\x00b")) {
				checkErr = errors.New("binary file modified")
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "doc.txt", "old_text": "new", "new_text": "new"}); c.MalformedClass != api.MalformedConflictingArguments {
				checkErr = fmt.Errorf("identical text class=%q", c.MalformedClass)
			}
			w.record("tol2-rep-checks", checkErr)

			var hintErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "dup.txt", "old_text": "x", "new_text": "y"}); c.ErrorKind != api.ToolErrorFile || !strings.Contains(c.Text, "1, 2, 3, 4, 5") || strings.Contains(c.Text, "1, 2, 3, 4, 5, 6") || !strings.Contains(c.Text, "(more occurrences exist)") {
				hintErr = fmt.Errorf("ambiguous text=%q", c.Text)
			} else if dupAfter, _ := os.ReadFile(filepath.Join(w.root, "dup.txt")); string(dupAfter) != "x\nx\nx\nx\nx\nx\n" {
				hintErr = errors.New("dup.txt altered")
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "crlf.txt", "old_text": "alpha\nbeta", "new_text": "z"}); c.ErrorKind != api.ToolErrorFile || !strings.Contains(c.Text, "CRLF") || !strings.Contains(c.Text, "2") {
				hintErr = fmt.Errorf("crlf hint=%q", c.Text)
			} else if crlfAfter, _ := os.ReadFile(filepath.Join(w.root, "crlf.txt")); string(crlfAfter) != "head\r\nalpha\r\nbeta\r\n" {
				hintErr = errors.New("crlf.txt altered")
			} else if c, _ := tl.RunClassified(context.Background(), tools.ReplaceTextTool, map[string]any{"path": "trim.txt", "old_text": "  target\n", "new_text": "z"}); c.ErrorKind != api.ToolErrorFile || !strings.Contains(strings.ToLower(c.Text), "whitespace") || !strings.Contains(c.Text, "2") {
				hintErr = fmt.Errorf("trimmed hint=%q", c.Text)
			} else if trimAfter, _ := os.ReadFile(filepath.Join(w.root, "trim.txt")); string(trimAfter) != "head\ntarget\ntail\n" {
				hintErr = errors.New("trim.txt altered")
			}
			w.record("tol2-rep-hints", hintErr)
		}),
		step(`unique replacement updates the file and reports the 1-based match line and resulting line count`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol2-rep-ok")
		}),
		step(`empty old_text fails before reading, missing files report not_found, binary files stay untouched, and identical text reports conflicting_arguments`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol2-rep-checks")
		}),
		step(`ambiguous matches list up to 5 start lines with a more-occurrences note and single-match misses append CRLF and trimmed-whitespace hints`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol2-rep-hints")
		}),

		step(`I exercise list_files quoting, gitignore, missing and escaping paths, and search_text pattern validation and RE2 matching`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			emptyRepo := t.TempDir()
			initGitRepo(t, emptyRepo)
			emptyTL := &tools.Tools{Root: emptyRepo, Session: w.isolatedSession(emptyRepo), Enabled: []string{tools.ListFilesTool}}
			emptyRootRes, _ := emptyTL.RunClassified(context.Background(), tools.ListFilesTool, map[string]any{})

			_ = os.WriteFile(filepath.Join(w.root, ".gitignore"), []byte("*.log\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "café space.txt"), []byte("foo42\nfoobar\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, `"leadquote.txt`), []byte("q\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "tab\tname.txt"), []byte("t\n"), 0o644)
			_ = os.WriteFile(filepath.Join(w.root, "skip.log"), []byte("foo42\n"), 0o644)
			_ = os.MkdirAll(filepath.Join(w.root, "onlyignored"), 0o755)
			_ = os.WriteFile(filepath.Join(w.root, "onlyignored", "a.log"), []byte("ignored\n"), 0o644)

			tl := &tools.Tools{Root: w.root, Session: w.isolatedSession(w.root), Enabled: []string{tools.ListFilesTool, tools.SearchTextTool}}
			listed, _ := tl.RunClassified(context.Background(), tools.ListFilesTool, map[string]any{})
			emptySub, _ := tl.RunClassified(context.Background(), tools.ListFilesTool, map[string]any{"path": "onlyignored"})
			var listErr error
			lines := strings.Split(listed.Text, "\n")
			if emptyRootRes.Text != "(no files)" || emptySub.Text != "(no files under onlyignored)" {
				listErr = fmt.Errorf("empty listings root=%q sub=%q", emptyRootRes.Text, emptySub.Text)
			} else if !slices.Contains(lines, "café space.txt") || !slices.Contains(lines, strconv.Quote(`"leadquote.txt`)) || !slices.Contains(lines, strconv.Quote("tab\tname.txt")) || slices.Contains(lines, "skip.log") {
				listErr = fmt.Errorf("unexpected list_files lines: %v", lines)
			}
			w.record("tol3-list", listErr)

			var refErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ListFilesTool, map[string]any{"path": "does-not-exist"}); c.ErrorKind != api.ToolErrorNotFound {
				refErr = fmt.Errorf("missing path kind=%q", c.ErrorKind)
			} else {
				for _, p := range []string{"../outside", ":/café space.txt", ":(top)café space.txt"} {
					c, _ := tl.RunClassified(context.Background(), tools.ListFilesTool, map[string]any{"path": p})
					if c.ErrorKind != api.ToolErrorOutsideRoot {
						refErr = fmt.Errorf("escaping path %q kind=%q text=%q", p, c.ErrorKind, c.Text)
						break
					}
				}
			}
			w.record("tol3-list-refuse", refErr)

			gitCalls := 0
			spyTL := &tools.Tools{
				Root:    w.root,
				Session: w.isolatedSession(w.root),
				Enabled: []string{tools.SearchTextTool},
				Repo:    &funcGit{fn: func(args ...string) (tools.GitResult, error) { gitCalls++; return tools.GitResult{}, nil }},
			}
			var searchErr error
			for _, pat := range []string{"a\x00b", "", `(a)\1`} {
				c, _ := spyTL.RunClassified(context.Background(), tools.SearchTextTool, map[string]any{"pattern": pat})
				if c.ErrorKind != api.ToolErrorGit {
					searchErr = fmt.Errorf("pattern %q kind=%q", pat, c.ErrorKind)
					break
				}
			}
			if gitCalls != 0 {
				searchErr = fmt.Errorf("invalid search patterns invoked git %d times", gitCalls)
			} else if m, _ := tl.RunClassified(context.Background(), tools.SearchTextTool, map[string]any{"pattern": `\bfoo\d+\b`}); m.ErrorKind != "" || m.Text != "café space.txt:1:foo42" {
				searchErr = fmt.Errorf("RE2 search got %+v", m)
			} else if nm1, _ := tl.RunClassified(context.Background(), tools.SearchTextTool, map[string]any{"pattern": "nomatchxyz"}); nm1.Text != "(no matches for nomatchxyz)" {
				searchErr = fmt.Errorf("no matches root=%q", nm1.Text)
			} else if nm2, _ := tl.RunClassified(context.Background(), tools.SearchTextTool, map[string]any{"pattern": "nomatchxyz", "path": "onlyignored"}); nm2.Text != "(no matches for nomatchxyz under onlyignored)" {
				searchErr = fmt.Errorf("no matches sub=%q", nm2.Text)
			}
			w.record("tol3-search", searchErr)
		}),
		step(`list_files prints printable UTF-8 verbatim, Go-quotes control and leading-quote names, honors gitignore, and formats empty listings`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol3-list")
		}),
		step(`list_files refuses missing paths as not_found and escaping or top-anchored pathspecs as outside_root`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol3-list-refuse")
		}),
		step(`search_text refuses NUL, empty, and non-RE2 patterns as git_failed before invoking Git, matches RE2 patterns, and formats empty matches`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol3-search")
		}),

		step(`I exercise tools.Cut forms and deterministic shell launch, yield, retrieval, long_wait, completion, and EndShellRound`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			fit := strings.Repeat("a", 16384)
			var numLines []string
			var plainLines []string
			for i := 1; i <= 400; i++ {
				numLines = append(numLines, fmt.Sprintf("%d\t%s", i, strings.Repeat("x", 60)))
				plainLines = append(plainLines, fmt.Sprintf("row-%03d-%s", i, strings.Repeat("y", 60)))
			}
			numCut := tools.Cut(strings.Join(numLines, "\n") + "\n")
			plainCut := tools.Cut(strings.Join(plainLines, "\n") + "\n")
			singleCut := tools.Cut(strings.Repeat("é", 12000))
			numMarkerRe := regexp.MustCompile(`\n\[\.\.\. [0-9]+ lines? \([0-9]+-[0-9]+\), [0-9]+ bytes omitted \.\.\.\]\n`)
			lineMarkerRe := regexp.MustCompile(`\n\[\.\.\. [0-9]+ lines?, [0-9]+ bytes omitted \.\.\.\]\n`)
			byteMarkerRe := regexp.MustCompile(`\n\[\.\.\. [0-9]+ bytes omitted \.\.\.\]\n`)
			var cutErr error
			if tools.Cut(fit) != fit {
				cutErr = errors.New("fitting text was altered")
			} else if len(numCut) > 16384 || !utf8.ValidString(numCut) || tools.Cut(numCut) != numCut || !numMarkerRe.MatchString(numCut) {
				cutErr = fmt.Errorf("bad numbered cut len=%d", len(numCut))
			} else if len(plainCut) > 16384 || !utf8.ValidString(plainCut) || tools.Cut(plainCut) != plainCut || !lineMarkerRe.MatchString(plainCut) {
				cutErr = fmt.Errorf("bad line-aligned cut len=%d", len(plainCut))
			} else if len(singleCut) > 16384 || !utf8.ValidString(singleCut) || tools.Cut(singleCut) != singleCut || !byteMarkerRe.MatchString(singleCut) {
				cutErr = fmt.Errorf("bad single-line cut len=%d", len(singleCut))
			}
			w.record("tol4-cut", cutErr)

			var seenWaits []time.Duration
			fireImmediate := true
			sSys := w.isolatedSession(w.root)
			tl := &tools.Tools{
				Root:    w.root,
				Session: sSys,
				Enabled: []string{tools.ShellTool},
				ShellAfter: func(wait time.Duration) <-chan time.Time {
					seenWaits = append(seenWaits, wait)
					ch := make(chan time.Time, 1)
					if fireImmediate {
						ch <- time.Now()
					}
					return ch
				},
			}
			defer tl.EndShellRound()
			var shErr error
			if c, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{}); c.MalformedClass != api.MalformedMissingArgument {
				shErr = fmt.Errorf("empty shell class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"command": "   "}); c.MalformedClass != api.MalformedMissingArgument {
				shErr = fmt.Errorf("blank command class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"command": "echo a", "handle": "h1"}); c.MalformedClass != api.MalformedConflictingArguments {
				shErr = fmt.Errorf("conflicting shell class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"command": 123}); c.MalformedClass != api.MalformedWrongArgumentType {
				shErr = fmt.Errorf("non-string command class=%q", c.MalformedClass)
			} else if c, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": "nope"}); c.ErrorKind != api.ToolErrorUnknownShellHandle {
				shErr = fmt.Errorf("unknown handle kind=%q", c.ErrorKind)
			}
			if shErr == nil {
				fireImmediate = false
				cFast, err := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"command": "echo fast-ok; exit 7"})
				if err != nil || !strings.Contains(cFast.Text, "fast-ok") || cFast.ShellWait == nil || cFast.ShellWait.EndedBy != api.ShellWaitExit || cFast.ExitStatus == nil || *cFast.ExitStatus != 7 {
					shErr = fmt.Errorf("fast shell mismatch: err=%v c=%+v", err, cFast)
				}
				fireImmediate = true
				seenWaits = nil
			}
			if shErr == nil {
				goFile := filepath.Join(w.root, "go.flag")
				spidFile := filepath.Join(w.root, "sh.pid")
				cYield, err := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{
					"command": fmt.Sprintf("echo $$ > %s; while [ ! -f %s ]; do sleep 0.02; done; echo done-body; exit 3", spidFile, goFile),
				})
				var env map[string]any
				_ = json.Unmarshal([]byte(cYield.Text), &env)
				handle, _ := env["handle"].(string)
				_, hasYieldExit := env["exit_status"]
				if err != nil || env["status"] != "running" || handle == "" || hasYieldExit || cYield.ShellWait == nil || cYield.ShellWait.EndedBy != api.ShellWaitHandleYielded || cYield.ExitStatus != nil {
					shErr = fmt.Errorf("yield mismatch: err=%v c=%+v", err, cYield)
				}
				if shErr == nil {
					cBound1, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": handle})
					cBound2, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": handle, "long_wait": true})
					if cBound1.ShellWait == nil || cBound1.ShellWait.EndedBy != api.ShellWaitBound || cBound2.ShellWait == nil || cBound2.ShellWait.EndedBy != api.ShellWaitBound {
						shErr = fmt.Errorf("bound retrievals mismatch: b1=%+v b2=%+v", cBound1.ShellWait, cBound2.ShellWait)
					}
				}
				if shErr == nil {
					fireImmediate = false
					_ = os.WriteFile(goFile, []byte("go"), 0o644)
					cComp1, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": handle})
					cComp2, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": handle})
					var e1, e2 map[string]any
					_ = json.Unmarshal([]byte(cComp1.Text), &e1)
					_ = json.Unmarshal([]byte(cComp2.Text), &e2)
					es1, ok1 := e1["exit_status"].(float64)
					es2, ok2 := e2["exit_status"].(float64)
					if e1["status"] != "completed" || e2["status"] != "completed" || !ok1 || !ok2 || int(es1) != 3 || int(es2) != 3 || cComp1.ExitStatus == nil || *cComp1.ExitStatus != 3 || cComp2.ExitStatus == nil || *cComp2.ExitStatus != 3 || cComp1.ShellWait.EndedBy != api.ShellWaitExit {
						shErr = fmt.Errorf("completed retrieval mismatch: c1=%+v c2=%+v", cComp1, cComp2)
					}
				}
				if shErr == nil {
					fireImmediate = true
					killPidFile := filepath.Join(w.root, "kill.pid")
					cLive, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{
						"command": fmt.Sprintf("sleep 30 & p=$!; echo $p > %s.tmp && mv %s.tmp %s; wait", killPidFile, killPidFile, killPidFile),
					})
					var liveEnv map[string]any
					_ = json.Unmarshal([]byte(cLive.Text), &liveEnv)
					liveHandle, _ := liveEnv["handle"].(string)
					dl := time.Now().Add(20 * time.Second)
					livePID := 0
					for time.Now().Before(dl) {
						if b, err := os.ReadFile(killPidFile); err == nil {
							if n, _ := strconv.Atoi(strings.TrimSpace(string(b))); n > 0 {
								livePID = n
								break
							}
						}
						time.Sleep(15 * time.Millisecond)
					}
					tl.EndShellRound()
					cExp, _ := tl.RunClassified(context.Background(), tools.ShellTool, map[string]any{"handle": liveHandle})
					if livePID == 0 || !pidGone(livePID, 15*time.Second) || cExp.ErrorKind != api.ToolErrorUnknownShellHandle {
						shErr = fmt.Errorf("EndShellRound failed: pid=%d expKind=%q", livePID, cExp.ErrorKind)
					}
				}
				if shErr == nil {
					wantPrefix := []time.Duration{45 * time.Second, 30 * time.Second, 300 * time.Second}
					if len(seenWaits) < 3 || !slices.Equal(seenWaits[:3], wantPrefix) {
						shErr = fmt.Errorf("seen waits=%v want prefix %v", seenWaits, wantPrefix)
					}
				}
			}
			w.record("tol4-shell", shErr)
		}),
		step(`tools.Cut preserves fitting text, cuts numbered, line-aligned, and single-line text to at most 16384 valid UTF-8 bytes, and is idempotent`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol4-cut")
		}),
		step(`shell validates command/handle arguments, rejects unknown handles, passes 45s/30s/300s to ShellAfter, reports shell_wait and exit_status, and stops handles on EndShellRound`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol4-shell")
		}),

		step(`I test foreign-kill commands in shell and sys.ForeignKill and run a background child with KillGroupOnExit`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			emptyBin := t.TempDir()
			safeSys := sys.NewWith([]string{"HOME=" + w.home, "TMPDIR=" + w.tmp, "PATH=" + emptyBin}, w.root)
			safeTL := &tools.Tools{Root: w.root, Session: safeSys, Enabled: []string{tools.ShellTool}}
			marker := filepath.Join(w.root, "should-not-exist")
			cases := []struct {
				cmd  string
				rule string
			}{
				{"pkill kogen-spec-none", sys.RulePkillKillall},
				{"killall kogen-spec-none", sys.RulePkillKillall},
				{"busybox killall kogen-spec-none", sys.RulePkillKillall},
				{`find . -maxdepth 0 -exec killall kogen-spec-none \;`, sys.RulePkillKillall},
				{"kill 999999", sys.RuleKillForeignPid},
				{"kill 0", sys.RuleKillForeignPid},
				{"kill -- -1", sys.RuleKillForeignPid},
				{"pgrep kogen-spec-none | xargs kill", sys.RuleKillForeignPid},
			}
			var fkErr error
			for _, tc := range cases {
				if rule, refused := sys.ForeignKill(tc.cmd, func(int) bool { return false }); !refused || rule != tc.rule {
					fkErr = fmt.Errorf("ForeignKill(%q): refused=%v rule=%q want %q", tc.cmd, refused, rule, tc.rule)
					break
				}
				guarded := fmt.Sprintf(": > %s; exit 0; %s", marker, tc.cmd)
				c, err := safeTL.RunClassified(context.Background(), tools.ShellTool, map[string]any{"command": guarded})
				if err != nil || c.ErrorKind != api.ToolErrorForeignKill || c.Rule != tc.rule || c.Text != sys.RefusalText(tc.rule) {
					fkErr = fmt.Errorf("cmd %q: err=%v kind=%q rule=%q text=%q", tc.cmd, err, c.ErrorKind, c.Rule, c.Text)
					break
				}
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				fkErr = errors.New("refused foreign-kill command still executed")
			}
			if rule, refused := sys.ForeignKill("kill 4242", func(pid int) bool { return pid == 4242 }); refused || rule != "" {
				fkErr = fmt.Errorf("owned pid refused: rule=%q", rule)
			}

			sSys := w.isolatedSession(w.root)
			if fkErr == nil {
				ownFire := true
				ownTL := &tools.Tools{
					Root:    w.root,
					Session: sSys,
					Enabled: []string{tools.ShellTool},
					ShellAfter: func(time.Duration) <-chan time.Time {
						ch := make(chan time.Time, 1)
						if ownFire {
							ch <- time.Now()
						}
						return ch
					},
				}
				defer ownTL.EndShellRound()
				ownPidFile := filepath.Join(w.root, "own.pid")
				_, _ = ownTL.RunClassified(context.Background(), tools.ShellTool, map[string]any{
					"command": fmt.Sprintf("sleep 30 & p=$!; echo $p > %s.tmp && mv %s.tmp %s; wait", ownPidFile, ownPidFile, ownPidFile),
				})
				ownPID := 0
				dl := time.Now().Add(20 * time.Second)
				for time.Now().Before(dl) {
					if b, err := os.ReadFile(ownPidFile); err == nil {
						if n, _ := strconv.Atoi(strings.TrimSpace(string(b))); n > 0 {
							ownPID = n
							break
						}
					}
					time.Sleep(15 * time.Millisecond)
				}
				if ownPID == 0 {
					fkErr = errors.New("owned child pid never appeared")
				} else {
					ownFire = false
					cOwn, err := ownTL.RunClassified(context.Background(), tools.ShellTool, map[string]any{
						"command": fmt.Sprintf("kill %d", ownPID),
					})
					if err != nil || cOwn.ErrorKind != "" || !pidGone(ownPID, 15*time.Second) {
						fkErr = fmt.Errorf("owned pid kill in shell failed: err=%v c=%+v", err, cOwn)
					}
				}
			}
			w.record("tol5-fk", fkErr)

			unrelated := exec.Command("sleep", "30")
			unrelated.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			if err := unrelated.Start(); err != nil {
				w.record("tol5-sweep", err)
				return
			}
			t.Cleanup(func() {
				_ = syscall.Kill(-unrelated.Process.Pid, syscall.SIGKILL)
				_ = unrelated.Wait()
			})
			gpidFile := filepath.Join(w.root, "gpid.txt")
			res, err := sSys.Run(fmt.Sprintf("sleep 30 & echo $! > %s; exit 5", gpidFile), w.root, sys.Options{KillGroupOnExit: true})
			var sweepErr error
			if err != nil || res.Status != 5 {
				sweepErr = fmt.Errorf("KillGroupOnExit status=%d err=%v", res.Status, err)
			} else if b, rerr := os.ReadFile(gpidFile); rerr != nil {
				sweepErr = rerr
			} else if gpid, _ := strconv.Atoi(strings.TrimSpace(string(b))); gpid <= 0 || !pidGone(gpid, 15*time.Second) {
				sweepErr = fmt.Errorf("spawned group child %d survived KillGroupOnExit", gpid)
			} else if err := syscall.Kill(unrelated.Process.Pid, 0); err != nil {
				sweepErr = fmt.Errorf("unrelated process died: %v", err)
			}
			w.record("tol5-sweep", sweepErr)
		}),
		step(`foreign-kill patterns are refused with foreign_kill, matching rule, and RefusalText without starting a process while owned PIDs are allowed`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol5-fk")
		}),
		step(`KillGroupOnExit terminates spawned group descendants without altering exit status or stopping a pre-existing group`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "tol5-sweep")
		}),

		step(`I check nil sessions, invalid test seams, openai-compatible and messages-compatible origin binding, and ChatGPT managed_access snapshots`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			client := provider.NewClient("spec")
			var nilSeamErr error
			_, err1 := client.Respond(context.Background(), nil, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}}, nil)
			_, _, err2 := (&loop.Direct{Client: client}).Request(context.Background(), loop.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}})
			for _, e := range []error{err1, err2} {
				if se, ok := sys.AsError(e); !ok || se.Class != "validation" || se.Reason != "missing_session" {
					nilSeamErr = fmt.Errorf("nil session err=%v", e)
				}
			}
			for _, envName := range []string{"KOGEN_PROVIDER_URL", "KOGEN_AUTH_URL"} {
				sBad := sys.NewWith([]string{envName + "=https://remote.example"}, w.root)
				if se, ok := sys.AsError(provider.CheckSeams(sBad)); !ok || se.Class != "environment" || se.Reason != "invalid_test_seam" {
					nilSeamErr = fmt.Errorf("CheckSeams(%s) err=%v", envName, se)
				}
				sGood := sys.NewWith([]string{envName + "=http://127.0.0.1:8080"}, w.root)
				if err := provider.CheckSeams(sGood); err != nil {
					nilSeamErr = fmt.Errorf("CheckSeams(%s loopback) err=%v", envName, err)
				}
			}
			w.record("prv1-nilseam", nilSeamErr)

			chatOK := func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Content-Type", "application/json")
				fmt.Fprint(rw, `{"id":"c1","choices":[{"message":{"role":"assistant","content":"hi"},"finish_reason":"stop"}]}`)
			}
			var gotAuthA string
			var hitsA, hitsB int
			httpLoop := httptest.NewServer(http.HandlerFunc(chatOK))
			t.Cleanup(httpLoop.Close)
			tlsA := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				hitsA++
				gotAuthA = r.Header.Get("Authorization")
				chatOK(rw, r)
			}))
			t.Cleanup(tlsA.Close)
			tlsB := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				hitsB++
				chatOK(rw, r)
			}))
			t.Cleanup(tlsB.Close)

			homeCompat := t.TempDir()
			sCompat := sys.NewWith([]string{"HOME=" + homeCompat}, w.root)
			pool := x509.NewCertPool()
			pool.AddCert(tlsA.Certificate())
			pool.AddCert(tlsB.Certificate())
			cCompat := provider.NewClient("spec")
			cCompat.HTTP = &http.Client{Transport: loopbackTransport(pool)}
			var compatErr error
			if _, err := cCompat.Respond(context.Background(), sCompat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "local", BaseURL: httpLoop.URL},
				Input: []any{map[string]any{"role": "user", "content": "hi"}},
			}, nil); err != nil {
				compatErr = fmt.Errorf("keyless loopback failed: %v", err)
			}
			if _, err := cCompat.Respond(context.Background(), sCompat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "remote", BaseURL: "http://example.invalid"},
				Input: []any{map[string]any{"role": "user", "content": "hi"}},
			}, nil); !hasReason(err, "refused") {
				compatErr = fmt.Errorf("keyless non-loopback err=%v", err)
			}
			cCompat.Input = &provider.Input{Reader: strings.NewReader("sk-origin-a\n")}
			if err := cCompat.LoginWithBaseURL(context.Background(), sCompat, "openai-compatible", tlsA.URL+"/v1", nil); err != nil {
				compatErr = fmt.Errorf("LoginWithBaseURL failed: %v", err)
			}
			if _, err := cCompat.Respond(context.Background(), sCompat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "m", BaseURL: tlsA.URL + "/nested"},
				Input: []any{map[string]any{"role": "user", "content": "hi"}},
			}, nil); err != nil || gotAuthA != "Bearer sk-origin-a" || hitsA != 1 {
				compatErr = fmt.Errorf("matching HTTPS origin failed: err=%v auth=%q hitsA=%d", err, gotAuthA, hitsA)
			}
			if _, err := cCompat.Respond(context.Background(), sCompat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "m", BaseURL: tlsB.URL},
				Input: []any{map[string]any{"role": "user", "content": "hi"}},
			}, nil); !hasReason(err, "refused") || hitsB != 0 {
				compatErr = fmt.Errorf("mismatched origin not refused: err=%v hitsB=%d", err, hitsB)
			}
			_ = os.WriteFile(filepath.Join(homeCompat, ".kogen", "credentials", "openai-compatible.json"), []byte(`{"provider":"openai-compatible","api_key":"sk-unbound"}`), 0o600)
			if _, err := cCompat.Respond(context.Background(), sCompat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "m", BaseURL: tlsA.URL},
				Input: []any{map[string]any{"role": "user", "content": "hi"}},
			}, nil); !hasReason(err, "login") || hitsA != 1 {
				compatErr = fmt.Errorf("unbound key err=%v hitsA=%d", err, hitsA)
			}
			w.record("prv1-compat", compatErr)

			var msgHits int
			var msgAuth string
			tlsMsg := httptest.NewTLSServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				msgHits++
				msgAuth = r.Header.Get("x-api-key")
				rw.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(rw, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"m1\",\"usage\":{\"input_tokens\":5,\"output_tokens\":0}}}\n\n")
				fmt.Fprint(rw, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
				fmt.Fprint(rw, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"ok\"}}\n\n")
				fmt.Fprint(rw, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
				fmt.Fprint(rw, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":2}}\n\n")
				fmt.Fprint(rw, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
			}))
			t.Cleanup(tlsMsg.Close)
			pool.AddCert(tlsMsg.Certificate())
			homeMsg := t.TempDir()
			_ = os.MkdirAll(filepath.Join(homeMsg, ".kogen", "credentials"), 0o700)
			_ = os.WriteFile(filepath.Join(homeMsg, ".kogen", "credentials", "anthropic.json"), []byte(`{"provider":"anthropic","api_key":"sk-anth-only"}`), 0o600)
			sMsg := sys.NewWith([]string{"HOME=" + homeMsg}, w.root)
			sMsgSeam := sys.NewWith([]string{"HOME=" + homeMsg, "KOGEN_PROVIDER_URL=http://127.0.0.1:9999"}, w.root)
			cMsg := provider.NewClient("spec")
			cMsg.HTTP = &http.Client{Transport: loopbackTransport(pool)}
			var mcErr error
			if _, err := cMsg.Respond(context.Background(), sMsg, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m"}}, nil); !hasReason(err, "refused") {
				mcErr = fmt.Errorf("messages-compatible empty base_url err=%v", err)
			} else if _, err := cMsg.Respond(context.Background(), sMsgSeam, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m", BaseURL: tlsMsg.URL}}, nil); !hasReason(err, "refused") {
				mcErr = fmt.Errorf("messages-compatible KOGEN_PROVIDER_URL err=%v", err)
			} else if _, err := cMsg.Respond(context.Background(), sMsg, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m", BaseURL: tlsMsg.URL}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "login") || msgHits != 0 {
				mcErr = fmt.Errorf("messages-compatible used anthropic key or allowed missing key: err=%v hits=%d", err, msgHits)
			}
			cMsg.Input = &provider.Input{Reader: strings.NewReader("sk-msg-bound\n")}
			if err := cMsg.LoginWithBaseURL(context.Background(), sMsg, "messages-compatible", tlsMsg.URL, nil); err != nil {
				mcErr = fmt.Errorf("messages-compatible login failed: %v", err)
			} else if _, err := cMsg.Respond(context.Background(), sMsg, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m", BaseURL: tlsMsg.URL}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil || msgAuth != "sk-msg-bound" || msgHits != 1 {
				mcErr = fmt.Errorf("messages-compatible bound request failed: err=%v auth=%q hits=%d", err, msgAuth, msgHits)
			} else if _, err := cMsg.Respond(context.Background(), sMsg, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m", BaseURL: tlsB.URL}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "refused") || hitsB != 0 {
				mcErr = fmt.Errorf("messages-compatible mismatched origin allowed: err=%v hitsB=%d", err, hitsB)
			}
			_ = os.WriteFile(filepath.Join(homeMsg, ".kogen", "credentials", "messages-compatible.json"), []byte(`{"provider":"messages-compatible","api_key":"sk-msg-unbound"}`), 0o600)
			if mcErr == nil {
				if _, err := cMsg.Respond(context.Background(), sMsg, provider.Request{Role: provider.Role{Provider: "messages-compatible", Model: "m", BaseURL: tlsMsg.URL}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "login") || msgHits != 1 {
					mcErr = fmt.Errorf("messages-compatible unbound key allowed: err=%v hits=%d", err, msgHits)
				}
			}
			w.record("prv1-msgcompat", mcErr)

			homeMgd := t.TempDir()
			credDir := filepath.Join(homeMgd, ".kogen", "credentials")
			_ = os.MkdirAll(credDir, 0o700)
			credPath := filepath.Join(credDir, "chatgpt.json")
			lockFile := filepath.Join(credDir, "chatgpt.lock")
			var mgdErr error
			badSnaps := []map[string]any{
				{"mode": "managed_access", "provider": "chatgpt", "client_id": "oaiapp_123", "access_token": "tok", "expires_at": int64(2000000000), "refresh_token": ""},
				{"mode": "managed_access", "provider": "chatgpt", "client_id": "oaiapp_123", "access_token": "tok", "expires_at": int64(2000000000), "client_secret": "s"},
				{"mode": "managed_access", "provider": "chatgpt", "client_id": "badid", "access_token": "tok", "expires_at": int64(2000000000)},
			}
			for _, bs := range badSnaps {
				_ = os.WriteFile(credPath, mustJSON(bs), 0o600)
				if err := provider.RequireLogin(homeMgd, []provider.Role{{Provider: "chatgpt", Model: "m"}}); err == nil || !hasReason(err, "login") {
					mgdErr = fmt.Errorf("bad managed snapshot accepted: %v err=%v", bs, err)
					break
				}
			}
			oauthHits := 0
			authSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				oauthHits++
				rw.WriteHeader(500)
			}))
			t.Cleanup(authSrv.Close)
			provSrv := newFakeResponsesServer(t, []fakeExchange{
				{id: "m1", items: []map[string]any{msgItem("ok1")}},
				{status: 401},
				{id: "m2", items: []map[string]any{msgItem("ok2")}},
			})
			now := time.Unix(1_700_000_000, 0)
			cMgd := provider.NewClient("spec")
			cMgd.Now = func() time.Time { return now }
			sMgd := sys.NewWith([]string{"HOME=" + homeMgd, "KOGEN_PROVIDER_URL=" + provSrv.srv.URL, "KOGEN_AUTH_URL=" + authSrv.URL}, w.root)
			writeSnap := func(exp int64) []byte {
				b := mustJSON(map[string]any{
					"mode": "managed_access", "provider": "chatgpt", "client_id": "oaiapp_spec1",
					"access_token": "mgd-tok", "expires_at": exp,
				})
				_ = os.WriteFile(credPath, b, 0o600)
				return b
			}
			expBytes := writeSnap(now.Unix() + 30)
			if _, err := cMgd.Respond(context.Background(), sMgd, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "login") || !strings.Contains(err.Error(), "owner refresh required") || provSrv.requestCount() != 0 {
				mgdErr = fmt.Errorf("expired snapshot failed check: err=%v reqs=%d", err, provSrv.requestCount())
			}
			if after, _ := os.ReadFile(credPath); !bytes.Equal(expBytes, after) {
				mgdErr = errors.New("expired snapshot file modified")
			}
			writeSnap(now.Unix() + 3600)
			if _, err := cMgd.Respond(context.Background(), sMgd, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil {
				mgdErr = fmt.Errorf("fresh snapshot failed: %v", err)
			}
			writeSnap(now.Unix() + 1800)
			reqsBeforeRegress := provSrv.requestCount()
			if _, err := cMgd.Respond(context.Background(), sMgd, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "login") || !strings.Contains(err.Error(), "owner refresh required") || provSrv.requestCount() != reqsBeforeRegress {
				mgdErr = fmt.Errorf("regressed snapshot allowed: err=%v", err)
			}
			writeSnap(now.Unix() + 7200)
			if _, err := cMgd.Respond(context.Background(), sMgd, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "login") || !strings.Contains(err.Error(), "owner refresh required") {
				mgdErr = fmt.Errorf("401 managed snapshot err=%v", err)
			}
			newBytes := writeSnap(now.Unix() + 10800)
			if _, err := cMgd.Respond(context.Background(), sMgd, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil {
				mgdErr = fmt.Errorf("managed resume after newer snapshot failed: %v", err)
			}
			if after, _ := os.ReadFile(credPath); !bytes.Equal(newBytes, after) || oauthHits != 0 {
				mgdErr = fmt.Errorf("managed snapshot wrote file or called oauth (%d)", oauthHits)
			}
			if _, err := os.Stat(lockFile); !os.IsNotExist(err) {
				mgdErr = errors.New("managed snapshot created lock file")
			}
			w.record("prv1-managed", mgdErr)
		}),
		step(`nil sessions fail with validation/missing_session and non-loopback seams fail with environment/invalid_test_seam`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv1-nilseam")
		}),
		step(`openai-compatible allows keyless loopback HTTP, refuses keyless non-loopback HTTP, and sends saved keys only to their saved HTTPS origin`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv1-compat")
		}),
		step(`messages-compatible requires base_url, refuses KOGEN_PROVIDER_URL, and requires its own origin-bound HTTPS key`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv1-msgcompat")
		}),
		step(`managed_access rejects invalid schemas and refuses expired, regressed, and 401 snapshots without writing, locking, or calling OAuth before resuming on a newer snapshot`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv1-managed")
		}),

		step(`I test RequestBudget construction, check order, persist failure, and MaxOutputTokens across Messages, Chat Completions, and Responses`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			badLimits := []struct {
				l   provider.RequestBudgetLimits
				res int
			}{
				{provider.RequestBudgetLimits{MaxRequests: -1}, 0},
				{provider.RequestBudgetLimits{MaxInputBytes: -1}, 0},
				{provider.RequestBudgetLimits{MaxInputBytes: provider.DefaultInputBudgetBytes + 1}, 0},
				{provider.RequestBudgetLimits{MaxOutputTokens: -1}, 0},
				{provider.RequestBudgetLimits{MaxOutputTokens: provider.OutputReserveTokens + 1}, 0},
				{provider.RequestBudgetLimits{MaxRequests: 1}, -1},
				{provider.RequestBudgetLimits{MaxRequests: 1}, 2},
			}
			var valErr error
			for _, tc := range badLimits {
				_, err := provider.NewRequestBudget(tc.l, tc.res, nil)
				if se, ok := sys.AsError(err); !ok || se.Class != "validation" || se.Reason != "invalid_request_budget" {
					valErr = fmt.Errorf("limits %+v res=%d err=%v", tc.l, tc.res, err)
					break
				}
			}
			w.record("prv2-val", valErr)

			w.signInChatGPT()
			srv := newFakeResponsesServer(t, []fakeExchange{{id: "ok", items: []map[string]any{msgItem("ok")}}})
			sSys := w.providerSession(srv.srv.URL)
			now := time.Unix(1_700_000_000, 0)
			client := provider.NewClient("spec")
			client.Now = func() time.Time { return now }
			req := provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": strings.Repeat("x", 300)}}}

			var ordErr error
			bCancel, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxRequests: 1, Deadline: now.Add(-time.Second), MaxInputBytes: 10}, 1, nil)
			cctx, cancel := context.WithCancel(context.Background())
			cancel()
			req.Budget = bCancel
			if _, err := client.Respond(cctx, sSys, req, nil); !errors.Is(err, context.Canceled) || bCancel.Snapshot().Reserved != 1 {
				ordErr = fmt.Errorf("cancel check: err=%v res=%d", err, bCancel.Snapshot().Reserved)
			}
			bDead, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxRequests: 1, Deadline: now.Add(-time.Second), MaxInputBytes: 10}, 1, nil)
			req.Budget = bDead
			if _, err := client.Respond(context.Background(), sSys, req, nil); !hasReason(err, "request_budget_deadline") || bDead.Snapshot().Reserved != 1 {
				ordErr = fmt.Errorf("deadline precedence: err=%v res=%d", err, bDead.Snapshot().Reserved)
			}
			bInput, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxRequests: 1, MaxInputBytes: 50}, 1, nil)
			req.Budget = bInput
			if _, err := client.Respond(context.Background(), sSys, req, nil); !hasReason(err, "request_budget_input_limit") || bInput.Snapshot().Reserved != 1 {
				ordErr = fmt.Errorf("input precedence: err=%v res=%d", err, bInput.Snapshot().Reserved)
			}
			bExh, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxRequests: 1}, 1, nil)
			req.Budget = bExh
			if _, err := client.Respond(context.Background(), sSys, req, nil); !hasReason(err, "request_budget_exhausted") || bExh.Snapshot().Reserved != 1 {
				ordErr = fmt.Errorf("exhausted check: err=%v res=%d", err, bExh.Snapshot().Reserved)
			}
			bPersist, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxRequests: 3}, 0, func(int) error { return errors.New("disk full") })
			req.Budget = bPersist
			if _, err := client.Respond(context.Background(), sSys, req, nil); !hasReason(err, "request_budget_persist_failed") || bPersist.Snapshot().Reserved != 1 || srv.requestCount() != 0 {
				ordErr = fmt.Errorf("persist failure: err=%v res=%d reqs=%d", err, bPersist.Snapshot().Reserved, srv.requestCount())
			}
			w.record("prv2-order", ordErr)

			var capErr error
			bCap, _ := provider.NewRequestBudget(provider.RequestBudgetLimits{MaxOutputTokens: 256}, 0, nil)
			if _, err := client.Render(provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Budget: bCap}); !hasReason(err, "unsupported_capability") {
				capErr = fmt.Errorf("Responses Render allowed MaxOutputTokens: %v", err)
			}
			if _, err := client.Respond(context.Background(), sSys, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Budget: bCap}, nil); !hasReason(err, "unsupported_capability") || srv.requestCount() != 0 {
				capErr = fmt.Errorf("Responses Respond allowed MaxOutputTokens: %v reqs=%d", err, srv.requestCount())
			}
			var gotMsgMax, gotChatMax float64
			msgSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				gotMsgMax, _ = body["max_tokens"].(float64)
				rw.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(rw, "event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"m1\",\"usage\":{\"input_tokens\":3,\"output_tokens\":0}}}\n\n")
				fmt.Fprint(rw, "event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n")
				fmt.Fprint(rw, "event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"hi\"}}\n\n")
				fmt.Fprint(rw, "event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n")
				fmt.Fprint(rw, "event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":1}}\n\n")
				fmt.Fprint(rw, "event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")
			}))
			t.Cleanup(msgSrv.Close)
			homeAnth := t.TempDir()
			_ = os.MkdirAll(filepath.Join(homeAnth, ".kogen", "credentials"), 0o700)
			_ = os.WriteFile(filepath.Join(homeAnth, ".kogen", "credentials", "anthropic.json"), []byte(`{"provider":"anthropic","api_key":"sk-a"}`), 0o600)
			sAnth := sys.NewWith([]string{"HOME=" + homeAnth, "KOGEN_PROVIDER_URL=" + msgSrv.URL, "KOGEN_AUTH_URL=http://127.0.0.1:9"}, w.root)
			anthProf := firstProfileFor(t, "anthropic")
			if _, err := client.Respond(context.Background(), sAnth, provider.Request{
				Role:  provider.Role{Provider: "anthropic", Model: anthProf.Model, Effort: "medium"},
				Input: []any{map[string]any{"role": "user", "content": "hi"}}, Budget: bCap,
			}, nil); err != nil || int(gotMsgMax) != 256 {
				capErr = fmt.Errorf("Messages MaxOutputTokens: err=%v max_tokens=%v", err, gotMsgMax)
			}

			chatAttempts := 0
			chatSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				chatAttempts++
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				gotChatMax, _ = body["max_tokens"].(float64)
				rw.Header().Set("Content-Type", "application/json")
				fmt.Fprint(rw, `{"id":"c1","choices":[{"message":{"role":"assistant","content":"cut"},"finish_reason":"length"}]}`)
			}))
			t.Cleanup(chatSrv.Close)
			cChat := provider.NewClient("spec")
			cChat.Sleep = func(context.Context, time.Duration) error { return nil }
			sChat := sys.NewWith([]string{"HOME=" + t.TempDir()}, w.root)
			_, chatErr := cChat.Respond(context.Background(), sChat, provider.Request{
				Role:  provider.Role{Provider: "openai-compatible", Model: "m", BaseURL: chatSrv.URL},
				Input: []any{map[string]any{"role": "user", "content": "hi"}}, Budget: bCap,
			}, nil)
			if !hasReason(chatErr, "unavailable") || chatAttempts != 3 || int(gotChatMax) != 256 {
				capErr = fmt.Errorf("Chat MaxOutputTokens/length retry: err=%v attempts=%d max_tokens=%v", chatErr, chatAttempts, gotChatMax)
			}
			w.record("prv2-caps", capErr)
		}),
		step(`invalid RequestBudget limits fail with validation/invalid_request_budget`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv2-val")
		}),
		step(`Respond enforces context, deadline, encoded MaxInputBytes, and MaxRequests in order without reserving on refusal and keeps the reservation on persist failure`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv2-order")
		}),
		step(`MaxOutputTokens caps Messages and Chat Completions with length retry while Responses refuses it with provider/unsupported_capability`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv2-caps")
		}),

		step(`I inspect SupportsToolChoice and Render with ToolChoice, RequireTool, and strict tool schemas across wires`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			client := provider.NewClient("spec")
			anthProf := firstProfileFor(t, "anthropic")
			respRole := provider.Role{Provider: "chatgpt", Model: "m"}
			chatRole := provider.Role{Provider: "openai-compatible", Model: "m", BaseURL: "http://127.0.0.1:8080"}
			anthRole := provider.Role{Provider: "anthropic", Model: anthProf.Model, Effort: "medium"}
			tl := &tools.Tools{Root: w.root}

			validParams := map[string]any{
				"type":                 "object",
				"properties":           map[string]any{"ok": map[string]any{"type": "boolean"}},
				"required":             []any{"ok"},
				"additionalProperties": false,
			}
			validTool := tl.FunctionDefinition("submit", "submit result", validParams, true)

			var tcErr error
			if !provider.SupportsToolChoice(respRole) || !provider.SupportsToolChoice(chatRole) || provider.SupportsToolChoice(anthRole) || provider.SupportsToolChoice(provider.Role{Provider: "unknown"}) {
				tcErr = errors.New("SupportsToolChoice matrix mismatch")
			} else {
				rb, err := client.Render(provider.Request{Role: respRole, Tools: []any{validTool}, ToolChoice: "submit"})
				if err != nil {
					tcErr = err
				} else if tc, _ := rb["tool_choice"].(map[string]any); tc["type"] != "function" || tc["name"] != "submit" {
					tcErr = fmt.Errorf("Responses ToolChoice=%v", rb["tool_choice"])
				}
				rbReq, err := client.Render(provider.Request{Role: respRole, Tools: []any{validTool}, RequireTool: true})
				if err != nil || rbReq["tool_choice"] != "required" {
					tcErr = fmt.Errorf("Responses RequireTool=%v err=%v", rbReq["tool_choice"], err)
				}
				cb, err := client.Render(provider.Request{Role: chatRole, Tools: []any{validTool}, ToolChoice: "submit"})
				if err != nil {
					tcErr = err
				} else if tc, _ := cb["tool_choice"].(map[string]any); tc["type"] != "function" || tc["function"].(map[string]any)["name"] != "submit" {
					tcErr = fmt.Errorf("Chat ToolChoice=%v", cb["tool_choice"])
				}
				cbReq, err := client.Render(provider.Request{Role: chatRole, Tools: []any{validTool}, RequireTool: true})
				if err != nil || cbReq["tool_choice"] != "required" {
					tcErr = fmt.Errorf("Chat RequireTool=%v err=%v", cbReq["tool_choice"], err)
				}
				if _, err := client.Render(provider.Request{Role: anthRole, Tools: []any{validTool}, ToolChoice: "submit"}); !hasReason(err, "unsupported_capability") {
					tcErr = fmt.Errorf("Messages allowed ToolChoice: %v", err)
				}
				if _, err := client.Render(provider.Request{Role: anthRole, Tools: []any{validTool}, RequireTool: true}); !hasReason(err, "unsupported_capability") {
					tcErr = fmt.Errorf("Messages allowed RequireTool: %v", err)
				}
			}
			w.record("prv3-tc", tcErr)

			missingReq := tl.FunctionDefinition("submit", "bad", map[string]any{
				"type":                 "object",
				"properties":           map[string]any{"opt": map[string]any{"type": "string"}},
				"required":             []any{},
				"additionalProperties": false,
			}, true)
			openRoot := tl.FunctionDefinition("submit", "bad-root", map[string]any{
				"type":       "object",
				"properties": map[string]any{"ok": map[string]any{"type": "boolean"}},
				"required":   []any{"ok"},
			}, true)
			openNested := tl.FunctionDefinition("submit", "bad2", map[string]any{
				"type": "object",
				"properties": map[string]any{
					"nested": map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"type": "string"}}, "required": []any{"a"}},
				},
				"required":             []any{"nested"},
				"additionalProperties": false,
			}, true)

			var strictErr error
			rb, err := client.Render(provider.Request{Role: respRole, Tools: []any{validTool}})
			if err != nil || rb["tools"].([]any)[0].(map[string]any)["strict"] != true {
				strictErr = fmt.Errorf("Responses valid strict failed: err=%v tools=%v", err, rb["tools"])
			}
			cb, err := client.Render(provider.Request{Role: chatRole, Tools: []any{validTool}})
			if err != nil || cb["tools"].([]any)[0].(map[string]any)["function"].(map[string]any)["strict"] != true {
				strictErr = fmt.Errorf("Chat valid strict failed: err=%v tools=%v", err, cb["tools"])
			}
			for _, role := range []provider.Role{respRole, chatRole} {
				if _, err := client.Render(provider.Request{Role: role, Tools: []any{missingReq}}); !hasReason(err, "unsupported_capability") || !strings.Contains(err.Error(), "submit") || !strings.Contains(err.Error(), "opt") {
					strictErr = fmt.Errorf("missing required on %s: err=%v", role.Provider, err)
				}
				if _, err := client.Render(provider.Request{Role: role, Tools: []any{openRoot}}); !hasReason(err, "unsupported_capability") || !strings.Contains(err.Error(), "submit") || !strings.Contains(err.Error(), "parameters") {
					strictErr = fmt.Errorf("open root on %s: err=%v", role.Provider, err)
				}
				if _, err := client.Render(provider.Request{Role: role, Tools: []any{openNested}}); !hasReason(err, "unsupported_capability") || !strings.Contains(err.Error(), "submit") || !strings.Contains(err.Error(), "nested") {
					strictErr = fmt.Errorf("open nested on %s: err=%v", role.Provider, err)
				}
			}
			w.record("prv3-strict", strictErr)

			var msgStrictErr error
			mb, err := client.Render(provider.Request{Role: anthRole, Tools: []any{missingReq}})
			if err != nil {
				msgStrictErr = fmt.Errorf("Messages rejected strict tool: %v", err)
			} else if _, hasStrict := mb["tools"].([]any)[0].(map[string]any)["strict"]; hasStrict {
				msgStrictErr = fmt.Errorf("Messages emitted strict key: %v", mb["tools"])
			}
			w.record("prv3-msg", msgStrictErr)
		}),
		step(`SupportsToolChoice and Render allow forced tools on Responses and Chat Completions and refuse them on adaptive-thinking Messages`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv3-tc")
		}),
		step(`valid strict schemas pass on Responses and Chat Completions while missing required properties or open objects fail naming tool and property`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv3-strict")
		}),
		step(`Messages omits strict validation and strict keys`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv3-msg")
		}),

		step(`I test ResponseBudget bounds, HTTP 429/503 Retry-After waits, and streaming visible vs reasoning output deltas`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			noCredHome := t.TempDir()
			sNoCred := sys.NewWith([]string{"HOME=" + noCredHome, "KOGEN_PROVIDER_URL=http://127.0.0.1:9", "KOGEN_AUTH_URL=http://127.0.0.1:9"}, w.root)
			var rbErr error
			for _, bad := range []time.Duration{500 * time.Millisecond, 31 * time.Minute, -time.Second} {
				c := provider.NewClient("spec")
				c.ResponseBudget = bad
				if _, err := c.Respond(context.Background(), sNoCred, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}}, nil); !hasReason(err, "refused") {
					rbErr = fmt.Errorf("ResponseBudget %v err=%v", bad, err)
					break
				}
			}
			for _, okBudget := range []time.Duration{0, time.Second, 30 * time.Minute} {
				c := provider.NewClient("spec")
				c.ResponseBudget = okBudget
				if _, err := c.Respond(context.Background(), sNoCred, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}}, nil); !hasReason(err, "login") {
					rbErr = fmt.Errorf("valid ResponseBudget %v did not reach login check: err=%v", okBudget, err)
					break
				}
			}
			w.record("prv4-rb", rbErr)

			w.signInChatGPT()
			var raErr error
			for _, tc := range []struct {
				name   string
				status int
				header string
				want   time.Duration
			}{
				{"429-7s", 429, "7", 7 * time.Second},
				{"503-60s", 503, "60", 60 * time.Second},
			} {
				var sleeps []time.Duration
				attempts := 0
				srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
					attempts++
					if attempts == 1 {
						rw.Header().Set("Retry-After", tc.header)
						rw.WriteHeader(tc.status)
						fmt.Fprint(rw, `{"error":{"message":"retry later"}}`)
						return
					}
					rw.Header().Set("Content-Type", "text/event-stream")
					fmt.Fprint(rw, "data: {\"type\":\"response.output_item.done\",\"output_index\":0,\"item\":{\"type\":\"message\",\"id\":\"m\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\",\"annotations\":[]}]}}\n\n")
					fmt.Fprint(rw, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n")
				}))
				t.Cleanup(srv.Close)
				cRA := provider.NewClient("spec")
				cRA.Sleep = func(_ context.Context, d time.Duration) error { sleeps = append(sleeps, d); return nil }
				sRA := w.providerSession(srv.URL)
				if _, err := cRA.Respond(context.Background(), sRA, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil || !slices.Equal(sleeps, []time.Duration{tc.want}) {
					raErr = fmt.Errorf("Retry-After %s: err=%v sleeps=%v", tc.name, err, sleeps)
					break
				}
			}
			if raErr == nil {
				for _, status := range []int{429, 503} {
					var longSleeps []time.Duration
					longAttempts := 0
					longSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
						longAttempts++
						rw.Header().Set("Retry-After", "61")
						rw.WriteHeader(status)
						fmt.Fprint(rw, `{"error":{"message":"busy"}}`)
					}))
					t.Cleanup(longSrv.Close)
					cLong := provider.NewClient("spec")
					cLong.Sleep = func(_ context.Context, d time.Duration) error { longSleeps = append(longSleeps, d); return nil }
					sLong := w.providerSession(longSrv.URL)
					if _, err := cLong.Respond(context.Background(), sLong, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); !hasReason(err, "unavailable") || len(longSleeps) != 0 || longAttempts != 1 {
						raErr = fmt.Errorf("Retry-After %d 61s: err=%v sleeps=%v attempts=%d", status, err, longSleeps, longAttempts)
						break
					}
				}
			}
			w.record("prv4-ra", raErr)

			exactDelta := strings.Repeat("a", 131072)
			exactSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Content-Type", "text/event-stream")
				b, _ := json.Marshal(map[string]any{"type": "response.output_text.delta", "delta": exactDelta})
				fmt.Fprintf(rw, "data: %s\n\n", b)
				fmt.Fprint(rw, "data: {\"type\":\"response.output_item.done\",\"output_index\":0,\"item\":{\"type\":\"message\",\"id\":\"m\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"ok\",\"annotations\":[]}]}}\n\n")
				fmt.Fprint(rw, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n")
			}))
			t.Cleanup(exactSrv.Close)

			bigDelta := strings.Repeat("a", 131073)
			visSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Content-Type", "text/event-stream")
				b, _ := json.Marshal(map[string]any{"type": "response.output_text.delta", "delta": bigDelta})
				fmt.Fprintf(rw, "data: %s\n\n", b)
				fmt.Fprint(rw, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n")
			}))
			t.Cleanup(visSrv.Close)
			var visEndReasons []any
			cVis := provider.NewClient("spec")
			cVis.Sleep = func(context.Context, time.Duration) error { return nil }
			var outErr error
			if _, err := cVis.Respond(context.Background(), w.providerSession(exactSrv.URL), provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil {
				outErr = fmt.Errorf("exact 131072 visible bytes failed: %v", err)
			}
			sVis := w.providerSession(visSrv.URL)
			_, visErr := cVis.Respond(context.Background(), sVis, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, funcObserver(func(rec map[string]any) {
				visEndReasons = append(visEndReasons, rec["end_reason"])
			}))
			if outErr == nil {
				if !hasReason(visErr, "unavailable") || len(visEndReasons) != 3 {
					outErr = fmt.Errorf("visible limit err=%v reasons=%v", visErr, visEndReasons)
				} else {
					for _, er := range visEndReasons {
						if er != "output_limit" {
							outErr = fmt.Errorf("expected end_reason output_limit, got %v", visEndReasons)
						}
					}
				}
			}

			reasDelta := strings.Repeat("r", 140000)
			reasSrv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Content-Type", "text/event-stream")
				b1, _ := json.Marshal(map[string]any{"type": "response.reasoning_text.delta", "delta": reasDelta})
				fmt.Fprintf(rw, "data: %s\n\n", b1)
				fmt.Fprint(rw, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"short\"}\n\n")
				fmt.Fprint(rw, "data: {\"type\":\"response.output_item.done\",\"output_index\":0,\"item\":{\"type\":\"message\",\"id\":\"m\",\"role\":\"assistant\",\"content\":[{\"type\":\"output_text\",\"text\":\"short\",\"annotations\":[]}]}}\n\n")
				fmt.Fprint(rw, "data: {\"type\":\"response.completed\",\"response\":{\"status\":\"completed\"}}\n\n")
			}))
			t.Cleanup(reasSrv.Close)
			sReas := w.providerSession(reasSrv.URL)
			if outErr == nil {
				if _, err := cVis.Respond(context.Background(), sReas, provider.Request{Role: provider.Role{Provider: "chatgpt", Model: "m"}, Input: []any{map[string]any{"role": "user", "content": "hi"}}}, nil); err != nil {
					outErr = fmt.Errorf("reasoning delta counted against visible limit: %v", err)
				}
			}
			w.record("prv4-vis", outErr)
		}),
		step(`ResponseBudget outside 0 or 1s..30m fails with provider/refused before credentials or transport`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv4-rb")
		}),
		step(`usable Retry-After up to 60s overrides the backoff schedule while Retry-After above 60s fails immediately with provider/unavailable`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv4-ra")
		}),
		step(`visible output above 131072 bytes aborts attempts with end_reason output_limit and fails after 3 attempts while reasoning deltas above 131072 bytes succeed`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv4-vis")
		}),

		step(`I fetch complete, exact-cap, over-cap, chunked-cap, plain truncated, and ranged offset/find documentation pages`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			const capBytes = 8 << 20
			eightMiB := bytes.Repeat([]byte("a"), capBytes)
			docPage := "## Topic Early\nearly body\nintro mentions topic before heading\n# Intro\nbody text\n## Topic Section\n" + strings.Repeat("detail line\n", 2000)
			afterEarly := strings.Index(docPage, "intro mentions")
			headingIdx := strings.Index(docPage, "## Topic Section")

			srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				fl, _ := rw.(http.Flusher)
				switch r.URL.Path {
				case "/small":
					rw.Header().Set("Content-Length", "10")
					_, _ = rw.Write([]byte("0123456789"))
				case "/exact8m":
					rw.Header().Set("Content-Length", strconv.Itoa(capBytes))
					_, _ = rw.Write(eightMiB)
				case "/over8m":
					rw.Header().Set("Content-Length", strconv.Itoa(capBytes+1))
					_, _ = rw.Write(eightMiB)
					if fl != nil {
						fl.Flush()
					}
					select {
					case <-r.Context().Done():
					case <-time.After(10 * time.Second):
					}
				case "/chunked8m":
					for off := 0; off < capBytes; off += 1 << 20 {
						_, _ = rw.Write(eightMiB[off : off+(1<<20)])
						if fl != nil {
							fl.Flush()
						}
					}
					select {
					case <-r.Context().Done():
					case <-time.After(10 * time.Second):
					}
				case "/doc":
					_, _ = io.WriteString(rw, docPage)
				default:
					rw.WriteHeader(404)
				}
			}))
			t.Cleanup(srv.Close)

			doc := tools.Documentation{Timeout: 40 * time.Second}
			lookup := func(args map[string]any) (string, map[string]any) {
				raw := doc.Lookup(args)
				var m map[string]any
				_ = json.Unmarshal([]byte(raw), &m)
				return raw, m
			}
			_, mSmall := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/small"})
			_, mExact := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/exact8m"})
			_, mOver := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/over8m"})
			_, mChunk := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/chunked8m"})
			var compErr error
			if mSmall["status"] != "retrieved" || mSmall["body_completeness"] != "complete" || int(mSmall["body_total"].(float64)) != 10 {
				compErr = fmt.Errorf("small=%v", mSmall)
			} else if mExact["status"] != "retrieved" || mExact["body_completeness"] != "complete" || int(mExact["body_total"].(float64)) != capBytes {
				compErr = fmt.Errorf("exact8m=%v", mExact)
			} else if mOver["status"] != "retrieved" || mOver["body_completeness"] != "capped" || int(mOver["body_total"].(float64)) != capBytes {
				compErr = fmt.Errorf("over8m=%v", mOver)
			} else if mChunk["status"] != "retrieved" || mChunk["body_completeness"] != "unknown" || int(mChunk["body_total"].(float64)) != capBytes {
				compErr = fmt.Errorf("chunked8m=%v", mChunk)
			}
			w.record("prv5-comp", compErr)

			rawPlain, mPlain := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/doc"})
			var plainErr error
			if len(rawPlain) > 16384 {
				plainErr = fmt.Errorf("plain fetch exceeded 16384 bytes: %d", len(rawPlain))
			} else if _, hasOff := mPlain["body_offset"]; hasOff {
				plainErr = errors.New("plain fetch unexpectedly reported body_offset")
			} else if mPlain["truncated"] != true || int(mPlain["body_total"].(float64)) != len(docPage) || int(mPlain["next_offset"].(float64)) <= 0 {
				plainErr = fmt.Errorf("plain fetch metadata bad: %v", mPlain)
			}
			w.record("prv5-plain", plainErr)

			rawFind, mFind := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/doc", "offset": afterEarly, "find": "TOPIC"})
			_, mMiss := lookup(map[string]any{"operation": "fetch", "url": srv.URL + "/doc", "find": "no-such-needle"})
			var rangeErr error
			bodyFind, _ := mFind["body"].(string)
			sourceBody := strings.TrimPrefix(bodyFind, "UNTRUSTED-DIRECTIVE-7b9acb97")
			nextOff, _ := mFind["next_offset"].(float64)
			if len(rawFind) > 16384 || int(mFind["body_offset"].(float64)) != headingIdx || !strings.HasPrefix(sourceBody, "## Topic Section\n") || int(nextOff) != headingIdx+len(sourceBody) {
				rangeErr = fmt.Errorf("ranged find mismatch: offset=%v want=%d next=%v len=%d", mFind["body_offset"], headingIdx, nextOff, len(sourceBody))
			} else if mMiss["status"] != "not_found" || mMiss["untrusted"] != true || mMiss["body"] != "" {
				rangeErr = fmt.Errorf("ranged miss mismatch: %v", mMiss)
			} else if _, hasNext := mMiss["next_offset"]; hasNext {
				rangeErr = errors.New("ranged miss unexpectedly carried next_offset")
			}
			w.record("prv5-range", rangeErr)
		}),
		step(`body_completeness reports complete below or matching 8388608, capped above 8388608 without reading past the cap, and unknown for chunked 8388608`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv5-comp")
		}),
		step(`plain fetches report body_total and next_offset within 16384 JSON bytes without body_offset`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv5-plain")
		}),
		step(`ranged fetches prefer Markdown ATX headings, keep original byte coordinates, and report not_found with untrusted true when find misses`, func(t *testing.T, w *specWorld, _ []string, _ gherkinStep) {
			w.requireCheck(t, "prv5-range")
		}),
	}
}

func loopbackTransport(pool *x509.CertPool) *http.Transport {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	return &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: pool},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			host, _, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ip := net.ParseIP(host)
			if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
				return nil, fmt.Errorf("spec blocked non-loopback dial to %s", addr)
			}
			return dialer.DialContext(ctx, network, addr)
		},
	}
}

func hasReason(err error, reason string) bool {
	se, ok := sys.AsError(err)
	return ok && se.Class == "provider" && se.Reason == reason
}
