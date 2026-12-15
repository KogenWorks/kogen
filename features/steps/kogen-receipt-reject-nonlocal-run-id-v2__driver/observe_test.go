package main

import (
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/KogenAI/kogen-coordinator/project"
	"github.com/KogenAI/kogen-executor/executor"
)

func acceptanceReceiptGuard(source string) (bool, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, source, nil, 0)
	if err != nil {
		return false, err
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Name.Name != "stamp" {
			continue
		}
		for _, stmt := range fn.Body.List {
			loop, ok := stmt.(*ast.RangeStmt)
			if !ok || len(loop.Body.List) == 0 {
				continue
			}
			guard, ok := acceptanceReceiptGuardStatement(loop.Body.List)
			if !ok || guard.Init != nil || len(guard.Body.List) != 1 {
				continue
			}
			switch end := guard.Body.List[0].(type) {
			case *ast.BranchStmt:
				if end.Tok != token.CONTINUE || end.Label != nil {
					continue
				}
			case *ast.ReturnStmt:
			default:
				continue
			}
			key, ok := loop.Key.(*ast.Ident)
			if !ok {
				continue
			}
			id := key.Name
			terms := map[string]bool{}
			var visit func(ast.Expr)
			visit = func(expr ast.Expr) {
				expr = ast.Unparen(expr)
				if or, ok := expr.(*ast.BinaryExpr); ok && or.Op == token.LOR {
					visit(or.X)
					visit(or.Y)
					return
				}
				var text strings.Builder
				if printer.Fprint(&text, fset, expr) == nil {
					terms[text.String()] = true
				}
			}
			visit(guard.Cond)
			if terms[id+` == ""`] && terms[id+` == "."`] && terms[id+` == ".."`] && terms["!filepath.IsLocal("+id+")"] && terms["filepath.Base("+id+") != "+id] {
				return true, nil
			}
		}
	}
	return false, nil
}

func acceptanceReceiptGuardStatement(stmts []ast.Stmt) (*ast.IfStmt, bool) {
	for _, stmt := range stmts {
		if guard, ok := stmt.(*ast.IfStmt); ok {
			return guard, true
		}
		assign, ok := stmt.(*ast.AssignStmt)
		if !ok || assign.Tok != token.DEFINE || len(assign.Rhs) != 1 {
			break
		}
		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			break
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "Join" {
			break
		}
		pkg, ok := selector.X.(*ast.Ident)
		if !ok || pkg.Name != "filepath" {
			break
		}
		for _, arg := range call.Args {
			switch arg.(type) {
			case *ast.BasicLit, *ast.Ident:
			default:
				return nil, false
			}
		}
	}
	return nil, false
}

func TestAcceptanceClaudeCodeReceiptRunIDs(t *testing.T) {
	args := flag.Args()
	if len(args) != 5 {
		t.Fatalf("got %d fixture arguments, want 5", len(args))
	}
	protected, err := acceptanceReceiptGuard(args[0])
	if err != nil {
		t.Fatal(err)
	}
	if !protected {
		t.Fatal("receipt guard absent: want all five rejection terms before accessing a result file; invalid IDs were not exercised")
	}
	var ignored []string
	if err := json.Unmarshal([]byte(args[4]), &ignored); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	runs := filepath.Join(root, ".kogen", "local", "runs")
	original := "{\"status\":\"stopped\"}\n"
	write := func(dir string) string {
		t.Helper()
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, "result.json")
		if err := os.WriteFile(p, []byte(original), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	read := func(p string) []byte {
		t.Helper()
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	valid, version, source := args[1], args[2], args[3]
	own := write(filepath.Join(runs, valid))
	unchanged := []string{
		write(runs),
		write(filepath.Join(root, ".kogen", "local")),
		write(filepath.Join(root, ".kogen", "local", "outside")),
		write(filepath.Join(runs, "abs")),
		write(filepath.Join(runs, "nested", "run")),
	}
	for _, id := range ignored {
		t.Run(id, func(t *testing.T) {
			r := claudeCodeReceipts{byRun: map[string]claudeCodeReceipt{
				id:    {version: version, source: source},
				valid: {version: version, source: source},
			}}
			if err := r.stamp(root); err != nil {
				t.Errorf("stamp error: got %v, want nil for ignored ID %q", err, id)
			}
			for _, p := range unchanged {
				if got := string(read(p)); got != original {
					t.Errorf("protected result %s: got %q, want %q", p, got, original)
				}
			}
			var got map[string]string
			if err := json.Unmarshal(read(own), &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"status": "stopped", "claude_code_version": version, "claude_code_source": source}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("valid result fields: got %v, want %v", got, want)
			}
			if err := os.WriteFile(own, []byte(original), 0o600); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func externalExecutor(project.Role) (executor.Executor, error) {
	panic("receipt stamping must not start an executor")
}
