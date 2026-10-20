// newdecls: top-level functions and types in package dir AFTER whose name is
// not declared in package dir BEFORE. Prints "name exported used" per decl;
// used = referenced from outside its own declaration. PoC for todd.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

func load(dir string) (*token.FileSet, []*ast.File, *types.Info) {
	fset := token.NewFileSet()
	var files []*ast.File
	paths, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	for _, p := range paths {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		files = append(files, f)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check("p", fset, files, info); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	return fset, files, info
}

func topNames(files []*ast.File) map[string]ast.Node {
	m := map[string]ast.Node{}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				name := d.Name.Name
				if d.Recv != nil {
					continue // methods come with their type
				}
				m[name] = d
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if ts, ok := s.(*ast.TypeSpec); ok {
						m[ts.Name.Name] = d
					}
				}
			}
		}
	}
	return m
}

func main() {
	_, before, _ := load(os.Args[1])
	_, after, info := load(os.Args[2])
	old := topNames(before)
	for name, node := range topNames(after) {
		if _, ok := old[name]; ok {
			continue
		}
		var obj types.Object
		for id, o := range info.Defs {
			if id.Name == name && o != nil && o.Parent() != nil && o.Parent().Parent() == types.Universe {
				obj = o
			}
		}
		// own ranges: the declaration and, for a type, its methods
		own := [][2]token.Pos{{node.Pos(), node.End()}}
		for _, f := range after {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv != nil && recvName(fd) == name {
					own = append(own, [2]token.Pos{fd.Pos(), fd.End()})
				}
			}
		}
		used := false
		for id, o := range info.Uses {
			if o != obj {
				continue
			}
			inside := false
			for _, r := range own {
				inside = inside || (id.Pos() >= r[0] && id.Pos() <= r[1])
			}
			used = used || !inside
		}
		fmt.Println(name, ast.IsExported(name), used)
	}
}

func recvName(fd *ast.FuncDecl) string {
	t := fd.Recv.List[0].Type
	if st, ok := t.(*ast.StarExpr); ok {
		t = st.X
	}
	if id, ok := t.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}
