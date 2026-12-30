// Command bindings prints, for each file of the module above its directory,
// the names that each declaration takes from another package, with the import
// path of that package, as the Go type checker resolves them (#2228).
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

// todd embeds it with a go.mod and a go.sum in .todd-bindings of a shadow
// copy's module root and runs it there:
//
//	go run -C .todd-bindings .
//
// Without an answer it prints nothing on stdout, says why on stderr and exits
// with a code that is not 0 (Q148).
func main() {
	root, _ := filepath.Abs("..")
	found, err := bindings(root)
	if err == nil {
		err = json.NewEncoder(os.Stdout).Encode(found)
	}
	if err != nil {
		panic(err)
	}
}

var errNoPackages = errors.New("go list gives no packages")

// binding is a name that the package at Path declares. Name is the name as the
// code writes it: x.F behind the import x, F from a dot import.
type binding struct{ Name, Path string }

// bindings maps each file of the module at root to its declarations, and each
// declaration to its bindings. They are in order, each one once. Inside one
// declaration a written form resolves to one package: an import name is unique
// in its file, and two dot imports cannot give the same name. So equal code and
// equal bindings mean that the names resolve to the same packages.
//
// A declaration without a binding has no entry. A file that the build of this
// platform leaves out, or that uses cgo, has none either. The packages load
// from source, their dependencies included. Code that does not type-check has
// the bindings that the type checker still finds.
func bindings(root string) (map[string]map[string][]binding, error) {
	env := append(os.Environ(), "GOFLAGS="+uncovered(os.Getenv("GOFLAGS")))
	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: root, Tests: true, Env: env}, "./...")
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, fmt.Errorf("%w in %s", errNoPackages, root)
	}
	for _, p := range pkgs {
		// For some failures go list or Load answers with a package that it
		// makes up. Only a real package has a directory.
		if p.Dir == "" {
			return nil, fmt.Errorf("go list gives no packages: %v", p.Errors)
		}
	}
	found := map[string]map[string][]binding{}
	// ./... leaves out a package below testdata that a test imports (Q158), so
	// the packages that the listed ones import count too.
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, f := range p.Syntax {
			name, _ := filepath.Rel(root, p.Fset.PositionFor(f.FileStart, false).Filename)
			// A file outside root has no entry: the standard library, the
			// module cache, a test main that go list generates. A vendored file
			// and a file of a module below root have one: the tests can run
			// their code.
			if filepath.IsLocal(name) {
				if found[name] == nil {
					found[name] = map[string][]binding{}
				}
				declared(p, f, found[name])
			}
		}
	})
	return found, nil
}

// uncovered is goflags without -cover (#1634): todd's coverage map run adds
// it, and under it go fails to build a test main that the load asks for.
func uncovered(goflags string) string {
	return strings.Join(slices.DeleteFunc(strings.Fields(goflags), func(flag string) bool { return flag == "-cover" }), " ")
}

// declared adds the bindings of each declaration of f to decls.
func declared(p *packages.Package, f *ast.File, decls map[string][]binding) {
	add := func(key string, n ast.Node) {
		if names := used(p, n); len(names) > 0 {
			names = append(names, decls[key]...)
			slices.SortFunc(names, func(a, b binding) int {
				return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Path, b.Path))
			})
			decls[key] = slices.Compact(names)
		}
	}
	inits := 0
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			key := funcKey(d)
			if key == "init" {
				key = fmt.Sprintf("init#%d", inits)
				inits++
			}
			add(key, d)
		case *ast.GenDecl:
			var repeated ast.Node // the last constant with an expression
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.TypeSpec:
					add(s.Name.Name, s)
				case *ast.ValueSpec:
					var n ast.Node = s
					if d.Tok == token.CONST && s.Values == nil && repeated != nil {
						n = repeated
					}
					repeated = n
					for _, name := range s.Names {
						add(name.Name, n)
					}
				}
			}
		}
	}
}

// funcKey is the name of d, for a method behind the name of its receiver
// type, as Shape names it.
func funcKey(d *ast.FuncDecl) string {
	key := d.Name.Name
	if d.Recv == nil {
		return key
	}
	for _, field := range d.Recv.List {
		ast.Inspect(field.Type, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && key == d.Name.Name {
				key = id.Name + "." + key
			}
			return key == d.Name.Name
		})
	}
	return key
}

// used are the bindings in n: each name behind an import, also one that its
// package does not declare, and each name from a dot import. A method and a
// field are in the scope of no package, so they are none.
func used(p *packages.Package, n ast.Node) []binding {
	var names []binding
	ast.Inspect(n, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			x, _ := n.X.(*ast.Ident)
			if o, ok := p.TypesInfo.Uses[x].(*types.PkgName); ok {
				names = append(names, binding{x.Name + "." + n.Sel.Name, o.Imported().Path()})
				return false
			}
		case *ast.Ident:
			o := p.TypesInfo.Uses[n]
			if o != nil && o.Pkg() != nil && o.Pkg() != p.Types && o.Parent() == o.Pkg().Scope() {
				names = append(names, binding{n.Name, o.Pkg().Path()})
			}
		}
		return true
	})
	return names
}
