package wiki

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// progressWriters are the unexported functions that write a progress
// document; an exported method reaching one must hold editMu.
var progressWriters = map[string]bool{"writeJourney": true, "writeStudy": true, "writeYAML": true, "writeYAMLs": true, "writeDoc": true, "importFolder": true}

// Every exported Store method that writes progress, directly or through
// unexported helpers, takes editMu first, so a method added later can't
// forget it (see TestOverlappingEarningsAreAllKept for why).
func TestEveryProgressWriterTakesTheEditLock(t *testing.T) {
	fset := token.NewFileSet()
	names, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	calls := map[string][]string{}
	locks := map[string]bool{}
	exported := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Body == nil {
				continue
			}
			name := fd.Name.Name
			exported[name] = ast.IsExported(name)
			if len(fd.Body.List) > 0 {
				if es, ok := fd.Body.List[0].(*ast.ExprStmt); ok {
					if ce, ok := es.X.(*ast.CallExpr); ok {
						if sel, ok := ce.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Lock" {
							if inner, ok := sel.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "editMu" {
								locks[name] = true
							}
						}
					}
				}
			}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if ce, ok := n.(*ast.CallExpr); ok {
					if se, ok := ce.Fun.(*ast.SelectorExpr); ok {
						if id, ok := se.X.(*ast.Ident); ok && id.Name == "s" {
							calls[name] = append(calls[name], se.Sel.Name)
						}
					}
				}
				return true
			})
		}
	}
	// writes follows unexported calls to a progress writer; an exported
	// callee that locks is its own concern.
	var writes func(string, map[string]bool) bool
	writes = func(m string, seen map[string]bool) bool {
		for _, c := range calls[m] {
			if progressWriters[c] {
				return true
			}
			if (exported[c] && locks[c]) || seen[c] {
				continue
			}
			seen[c] = true
			if writes(c, seen) {
				return true
			}
		}
		return false
	}
	var missing []string
	for m := range calls {
		if exported[m] && !locks[m] && writes(m, map[string]bool{}) {
			missing = append(missing, m)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("these write progress without taking editMu first: %s", strings.Join(missing, ", "))
	}
}
