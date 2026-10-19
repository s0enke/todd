// Command analyze looks at Go packages whose test build failed and says, per
// error, whether it is unscaffolded. todd embeds this file and runs it with
// `go run` in the project's toolchain, so it uses the standard library only
// and decides from AST and type information, never from message text.
//
// Usage: analyze <import path>...
// Prints {"errors":[{"pos":..,"kind":..}]}. kind is "missing" (a test uses a
// name with no declaration), "syntax" (parse error) or "other".
package main

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

type finding struct {
	Pos  string `json:"pos"`
	Kind string `json:"kind"`
}

func main() {
	out := struct {
		Errors []finding `json:"errors"`
	}{Errors: []finding{}}
	for _, path := range os.Args[1:] {
		out.Errors = append(out.Errors, check(path)...)
	}
	if err := json.NewEncoder(os.Stdout).Encode(out); err != nil {
		os.Exit(1)
	}
}

// check parses and type-checks one package with its test files.
func check(path string) []finding {
	bp, err := build.Import(path, ".", 0)
	if err != nil {
		return []finding{{path, "other"}}
	}
	fset := token.NewFileSet()
	var syntax []finding
	parse := func(names []string) []*ast.File {
		var files []*ast.File
		for _, name := range names {
			f, err := parser.ParseFile(fset, filepath.Join(bp.Dir, name), nil, parser.AllErrors)
			var list scanner.ErrorList
			switch {
			case errors.As(err, &list):
				for _, e := range list {
					syntax = append(syntax, finding{e.Pos.String(), "syntax"})
				}
			case err != nil:
				syntax = append(syntax, finding{name, "syntax"})
			}
			files = append(files, f)
		}
		return files
	}
	pkgFiles := parse(append(append([]string{}, bp.GoFiles...), bp.TestGoFiles...))
	xFiles := parse(bp.XTestGoFiles)
	if len(syntax) > 0 {
		return syntax
	}

	var errs []error
	src := importer.ForCompiler(fset, "source", nil)
	conf := types.Config{Importer: src, Error: func(err error) { errs = append(errs, err) }}
	pkg, _ := conf.Check(path, fset, pkgFiles, nil)
	found := classify(fset, pkg, pkgFiles, errs)
	if len(xFiles) > 0 {
		// The external test package sees the package with its in-package tests.
		errs = nil
		conf.Importer = importerFunc(func(p string) (*types.Package, error) {
			if p == path {
				return pkg, nil
			}
			return src.Import(p)
		})
		xpkg, _ := conf.Check(path+"_test", fset, xFiles, nil)
		found = append(found, classify(fset, xpkg, xFiles, errs)...)
	}
	return found
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

// classify: an error is "missing" when it sits exactly on an identifier in
// a test file that names nothing in scope at that point.
func classify(fset *token.FileSet, pkg *types.Package, files []*ast.File, errs []error) []finding {
	var found []finding
	for _, err := range errs {
		var te types.Error
		if !errors.As(err, &te) {
			found = append(found, finding{"", "other"})
			continue
		}
		f := finding{fset.Position(te.Pos).String(), "other"}
		id := lookupIdent(files, te.Pos)
		if id != nil && pkg != nil && strings.HasSuffix(fset.File(te.Pos).Name(), "_test.go") {
			if s := pkg.Scope().Innermost(te.Pos); s != nil {
				if _, obj := s.LookupParent(id.Name, te.Pos); obj == nil {
					f.Kind = "missing"
				}
			}
		}
		found = append(found, f)
	}
	return found
}

// lookupIdent returns the identifier starting at pos if it is resolved by a
// scope lookup: not a selector's name, a composite literal key or a label.
func lookupIdent(files []*ast.File, pos token.Pos) *ast.Ident {
	for _, f := range files {
		if pos < f.FileStart || pos > f.FileEnd {
			continue
		}
		other := map[*ast.Ident]bool{}
		var at *ast.Ident
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if n.Pos() == pos {
					at = n
				}
			case *ast.SelectorExpr:
				other[n.Sel] = true
			case *ast.CompositeLit:
				for _, e := range n.Elts {
					if kv, ok := e.(*ast.KeyValueExpr); ok {
						if id, ok := kv.Key.(*ast.Ident); ok {
							other[id] = true
						}
					}
				}
			case *ast.BranchStmt:
				other[n.Label] = true
			case *ast.LabeledStmt:
				other[n.Label] = true
			}
			return true
		})
		if at != nil && !other[at] {
			return at
		}
	}
	return nil
}
