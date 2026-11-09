package golang

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
)

// Mentions: the tests of the test files files (path -> source) whose source
// mentions one of names, and the lines (file -> lines) of the other
// functions that do (#298), also through the types and consts that mention
// one: a const built from it, a type that embeds it, a method of such a
// type. A local of the same name counts too; it only makes the scope larger.
// whole: what runs before every test (init, TestMain, a var) or a test of
// another kind (Example, Fuzz) mentions one.
func (Go) Mentions(files map[string][]byte, names []string) (tests []string, helpers map[string]map[int]bool, whole bool, err error) {
	fset := token.NewFileSet()
	type decl struct {
		file string
		node ast.Decl
	}
	var decls []decl
	for path, src := range files {
		f, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, nil, false, err
		}
		for _, d := range f.Decls {
			decls = append(decls, decl{path, d})
		}
	}
	named := map[string]bool{}
	for _, n := range names {
		named[n] = true
	}
	mentions := func(n ast.Node) bool {
		found := false
		ast.Inspect(n, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok && named[id.Name] {
				found = true
			}
			return true
		})
		return found
	}
	for grew := true; grew; {
		grew = false
		for _, d := range decls {
			if g, ok := d.node.(*ast.GenDecl); ok {
				for _, s := range g.Specs {
					for _, name := range declared(s) {
						if !named[name] && mentions(s) {
							named[name], grew = true, true
						}
					}
				}
			}
		}
	}
	helpers = map[string]map[int]bool{}
	for _, d := range decls {
		if !mentions(d.node) {
			continue
		}
		fn, ok := d.node.(*ast.FuncDecl)
		switch {
		case !ok && d.node.(*ast.GenDecl).Tok == token.VAR, ok && !helper(fn):
			return nil, nil, true, nil
		case ok && isTest(fn):
			tests = append(tests, fn.Name.Name)
		case ok:
			if helpers[d.file] == nil {
				helpers[d.file] = map[int]bool{}
			}
			for line := fset.Position(fn.Pos()).Line; line <= fset.Position(fn.End()).Line; line++ {
				helpers[d.file][line] = true
			}
		}
	}
	slices.Sort(tests)
	return tests, helpers, false, nil
}

// declared names what the spec s declares: a type, consts or vars, or
// nothing for an import.
func declared(s ast.Spec) []string {
	switch s := s.(type) {
	case *ast.TypeSpec:
		return []string{s.Name.Name}
	case *ast.ValueSpec:
		var names []string
		for _, id := range s.Names {
			names = append(names, id.Name)
		}
		return names
	}
	return nil
}
