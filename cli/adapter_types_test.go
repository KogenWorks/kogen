package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The adapters live in kogen-executor. A fix made in a copy here changes nothing in the program.

// adapterTypes returns one line for each type under root that declares both Describe and Start,
// the methods of the Executor interface of kogen-executor, naming the files that declare them.
// Only names count, not signatures, and a method that comes from an embedded type is not declared.
// Test files, testdata and root/third_party are not checked.
func adapterTypes(root string) ([]string, error) {
	type declared struct{ dir, typeName string }
	describe, start := map[declared]string{}, map[declared]string{}
	// The files are parsed one by one, so that build constraints hide none of them.
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path == filepath.Join(root, "third_party") || entry.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		for _, decl := range file.Decls {
			method, ok := decl.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				continue
			}
			key := declared{filepath.Dir(path), receiverName(method.Recv.List[0].Type)}
			switch method.Name.Name {
			case "Describe":
				describe[key] = path
			case "Start":
				start[key] = path
			}
		}
		return nil
	})
	var found []string
	for key, describeFile := range describe {
		if startFile, ok := start[key]; ok {
			found = append(found, "type "+key.typeName+": Describe in "+describeFile+", Start in "+startFile)
		}
	}
	slices.Sort(found)
	return found, err
}

// receiverName is the type name of a receiver written as T, *T, T[P] or *T[P, Q].
func receiverName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.StarExpr:
		return receiverName(e.X)
	case *ast.ParenExpr:
		return receiverName(e.X)
	case *ast.IndexExpr:
		return receiverName(e.X)
	case *ast.IndexListExpr:
		return receiverName(e.X)
	}
	return ""
}

func TestAdapterCopyStaysDeleted(t *testing.T) {
	if _, err := os.Stat("internal/claudecode"); !os.IsNotExist(err) {
		t.Errorf("stat internal/claudecode: got %v, want a folder that does not exist", err)
	}
	out, err := exec.Command("go", "list", "./...").Output()
	if err != nil {
		t.Fatal(err)
	}
	packages := strings.Fields(string(out))
	if !slices.Contains(packages, "kogen") {
		t.Errorf("go list ./...: got %v, want kogen among them", packages)
	}
	for _, name := range packages {
		if strings.HasSuffix(name, "internal/claudecode") {
			t.Errorf("go list ./...: got %s, want no package ending in internal/claudecode", name)
		}
	}
}

func TestNoPackageDeclaresAnAdapter(t *testing.T) {
	found, err := adapterTypes(".")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 0 {
		t.Errorf("types with Describe and Start: got\n%s\nwant none, adapters belong in kogen-executor", strings.Join(found, "\n"))
	}
}

func TestAdapterTypesReportsDeclaredMethods(t *testing.T) {
	const (
		describe = "func (a adapter) Describe() {}\n"
		start    = "func (a *adapter) Start() {}\n"
	)
	for _, tc := range []struct {
		name  string
		files map[string]string
		// The files that the one finding names; no finding when empty.
		want []string
	}{
		{"both methods", map[string]string{"made/up.go": describe + start}, []string{"made/up.go"}},
		{"two files", map[string]string{"made/a.go": describe, "made/b.go": start}, []string{"made/a.go", "made/b.go"}},
		{"generic type", map[string]string{"made/up.go": "func (a adapter[T]) Describe() {}\nfunc (a *adapter[T]) Start() {}\n"}, []string{"made/up.go"}},
		{"build constraint", map[string]string{"made/up.go": "//go:build never\n\npackage made\n" + describe + start}, []string{"made/up.go"}},
		{"only Start", map[string]string{"made/up.go": start}, nil},
		{"one method on each of two types", map[string]string{"made/up.go": describe + "func (o other) Start() {}\n"}, nil},
		{"one method in each of two packages", map[string]string{"made/a.go": describe, "up/b.go": start}, nil},
		{"test file", map[string]string{"made/up_test.go": describe + start}, nil},
		{"testdata", map[string]string{"made/testdata/up.go": describe + start}, nil},
		{"third_party", map[string]string{"third_party/made/up.go": describe + start}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, source := range tc.files {
				if !strings.Contains(source, "package ") {
					source = "package made\n" + source
				}
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			found, err := adapterTypes(root)
			if err != nil {
				t.Fatal(err)
			}
			if want := min(len(tc.want), 1); len(found) != want {
				t.Fatalf("findings: got %q, want %d", found, want)
			}
			for _, name := range tc.want {
				if !strings.Contains(found[0], filepath.Join(root, name)) {
					t.Errorf("finding: got %q, want it to name %s", found[0], name)
				}
			}
		})
	}
}
