package golang

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// TestFileEdit: what the edit from old to new changes in a _test.go file
// next to its Test functions (#298): the lines, in old, of the functions it
// changes or removes (helpers), the types and consts it changes or removes
// (decls), and whether it changes more than those and adds more than
// functions, types, consts, imports and methods of an added type (other).
// What runs before the tests (var, init, TestMain), a test that is no Test
// function (Example, Fuzz), how the file builds (//go: comments, blank and
// dot imports), a predeclared name shadowed, an old type given a method and
// a changed import are other changes. A declaration's comments belong to it.
func (Go) TestFileEdit(old, new []byte) (lang.TestFileEdit, error) {
	was, err := nonTestParts(old)
	if err != nil {
		return lang.TestFileEdit{}, err
	}
	now, err := nonTestParts(new)
	if err != nil {
		return lang.TestFileEdit{}, err
	}
	e := lang.TestFileEdit{Helpers: map[int]bool{}}
	other := lang.TestFileEdit{Other: true}
	changed := map[string]bool{} // the changed or removed helpers, by funcKey
	for text, nodes := range was.parts {
		for _, n := range nodes[min(len(now.parts[text]), len(nodes)):] {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if !helper(n) {
					return other, nil
				}
				changed[funcKey(n)] = true
				for line := was.fset.Position(n.Pos()).Line; line <= was.fset.Position(n.End()).Line; line++ {
					e.Helpers[line] = true
				}
			case *ast.GenDecl: // a type, const or var: an import is a spec
				if n.Tok == token.VAR {
					return other, nil
				}
				for _, s := range n.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						e.Decls = append(e.Decls, s.Name.Name)
					case *ast.ValueSpec:
						for _, id := range s.Names {
							e.Decls = append(e.Decls, id.Name)
						}
					}
				}
			case *ast.ImportSpec: // gone with the tests that used it: the build checks nothing else does (#484)
				if n.Name != nil && (n.Name.Name == "_" || n.Name.Name == ".") || imports(now, n.Path.Value) {
					return other, nil
				}
			default:
				return other, nil
			}
		}
	}
	slices.Sort(e.Decls)
	var added []ast.Node
	own := map[string]bool{} // the added types
	for text, nodes := range now.parts {
		for _, n := range nodes[min(len(was.parts[text]), len(nodes)):] {
			added = append(added, n)
			if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.TYPE {
				for _, s := range g.Specs {
					own[s.(*ast.TypeSpec).Name.Name] = true
				}
			}
		}
	}
	addedSet := map[string]bool{}
	onlyNames := true // the add is only names a test could call and methods on added types
	for _, n := range added {
		fn, ok := n.(*ast.FuncDecl)
		version := ok && changed[funcKey(fn)] // a changed helper's new version
		if !version && !addition(n, own) {
			return other, nil
		}
		if !version {
			if runsOnItsOwn(n) {
				onlyNames = false
			}
			for _, name := range addedNames(n) {
				addedSet[name] = true
			}
		}
	}
	if onlyNames { // anything that runs on its own takes effect unnamed, so it is judged
		e.Added = slices.Sorted(maps.Keys(addedSet))
	}
	return e, nil
}

// runsOnItsOwn: the added node takes effect without a test naming it, so an
// edit adding it is no unused addition (#1052): a var's initializer runs at
// package init, go test runs an Example or a Fuzz, and an alias can give an
// old type a new method (#675), which an old test that uses the type then
// runs. A helper, a new (non-alias) type, a const and a method on an added
// type do not; a method keeps its name, so helper is true for it (init and
// TestMain never reach here, they are other).
func runsOnItsOwn(n ast.Node) bool {
	switch n := n.(type) {
	case *ast.FuncDecl:
		return !helper(n)
	case *ast.GenDecl:
		if n.Tok == token.VAR {
			return true
		}
		for _, s := range n.Specs {
			if t, ok := s.(*ast.TypeSpec); ok && t.Assign.IsValid() {
				return true
			}
		}
	}
	return false
}

// addedNames are the names a test could call that the added node n declares
// (#1052): a helper function, a type or a const. A method, a var, an
// example, init and TestMain are not names a test calls.
func addedNames(n ast.Node) []string {
	switch n := n.(type) {
	case *ast.FuncDecl:
		if n.Recv == nil && helper(n) {
			return []string{n.Name.Name}
		}
	case *ast.GenDecl:
		if n.Tok != token.TYPE && n.Tok != token.CONST {
			return nil
		}
		var names []string
		for _, s := range n.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				names = append(names, s.Name.Name)
			case *ast.ValueSpec:
				for _, id := range s.Names {
					names = append(names, id.Name)
				}
			}
		}
		return names
	}
	return nil
}

// imports: f imports path (quoted, as in the source), under any name.
func imports(f nonTest, path string) bool {
	for _, nodes := range f.parts {
		for _, n := range nodes {
			if s, ok := n.(*ast.ImportSpec); ok && s.Path.Value == path {
				return true
			}
		}
	}
	return false
}

// nonTest is a _test.go file but its tests, in parts by their text: the
// package clause (no node), each import, each other declaration with its
// comments, and each comment that belongs to no declaration.
type nonTest struct {
	fset  *token.FileSet
	parts map[string][]ast.Node
}

func nonTestParts(src []byte) (nonTest, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nonTest{}, err
	}
	comments := ast.NewCommentMap(fset, f, f.Comments)
	owned := map[*ast.CommentGroup]bool{} // a test's or a declaration's
	parts := map[string][]ast.Node{"package " + f.Name.Name: {nil}}
	add := func(n ast.Node) {
		var b strings.Builder
		_ = printer.Fprint(&b, fset, n) // a parsed node prints
		for _, g := range comments.Filter(n).Comments() {
			owned[g] = true
			for _, c := range g.List {
				b.WriteString("\n" + c.Text)
			}
		}
		parts[b.String()] = append(parts[b.String()], n)
	}
	for _, d := range f.Decls {
		if isTest(d) {
			for _, g := range comments.Filter(d).Comments() {
				owned[g] = true
			}
		} else if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			for _, s := range g.Specs {
				add(s)
			}
		} else {
			add(d)
		}
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if !owned[g] {
				parts[c.Text] = append(parts[c.Text], c)
			}
		}
	}
	return nonTest{fset, parts}, nil
}

// helper: fn is a function the tests may call, not one that runs before
// them or is a test itself.
func helper(fn *ast.FuncDecl) bool {
	name := fn.Name.Name
	return name != "init" && name != "TestMain" && !strings.HasPrefix(name, "Example") && !strings.HasPrefix(name, "Fuzz")
}

// funcKey names a function, a method with its receiver's type.
func funcKey(fn *ast.FuncDecl) string {
	if fn.Recv != nil {
		return receiver(fn.Recv.List[0].Type) + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// addition: the added node n changes no old test; own are the added types.
// The package clause is never added: a new one goes with the old one.
func addition(n ast.Node, own map[string]bool) bool {
	switch n := n.(type) {
	case *ast.Comment:
		return !strings.HasPrefix(n.Text, "//go:")
	case *ast.ImportSpec:
		return n.Name == nil || n.Name.Name != "_" && n.Name.Name != "."
	case *ast.FuncDecl:
		if n.Recv != nil {
			return own[receiver(n.Recv.List[0].Type)]
		}
		return n.Name.Name != "init" && n.Name.Name != "TestMain" && !predeclared(n.Name)
	}
	g := n.(*ast.GenDecl)
	if g.Tok == token.VAR && calls(g) {
		return false // its initializer may run code at init (#985)
	}
	for _, s := range g.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			if predeclared(s.Name) {
				return false
			}
		case *ast.ValueSpec:
			for _, id := range s.Names {
				if predeclared(id) {
					return false
				}
			}
		}
	}
	return true
}

// receiver names the type of a method's receiver, or "" for a generic one.
func receiver(e ast.Expr) string {
	if s, ok := e.(*ast.StarExpr); ok {
		e = s.X
	}
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func predeclared(id *ast.Ident) bool {
	return types.Universe.Lookup(id.Name) != nil
}

// calls: n has a call in it. A conversion looks the same without types,
// so it counts as one (#985).
func calls(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		_, call := n.(*ast.CallExpr)
		found = found || call
		return !found
	})
	return found
}
