package golang

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"strings"
)

// OnlyAdds: NonTestChanges finds neither a changed helper nor another
// change.
func (g Go) OnlyAdds(old, new []byte) (bool, error) {
	helpers, other, err := g.NonTestChanges(old, new)
	return len(helpers) == 0 && !other, err
}

// NonTestChanges: what the edit from old to new changes in a _test.go file
// next to its Test functions (#298): the lines, in old, of the functions it
// changes or removes (helpers), and whether it changes more than those and
// adds more than functions, types, consts, imports and methods of an added
// type (other). What runs before the tests (var, init, TestMain), a test
// that is no Test function (Example, Fuzz), how the file builds (//go:
// comments, blank and dot imports), a predeclared name shadowed, an old type
// given a method and a change to any other declaration or group are other
// changes. A declaration's comments belong to it.
func (Go) NonTestChanges(old, new []byte) (helpers map[int]bool, other bool, err error) {
	was, err := nonTestParts(old)
	if err != nil {
		return nil, false, err
	}
	now, err := nonTestParts(new)
	if err != nil {
		return nil, false, err
	}
	helpers = map[int]bool{}
	changed := map[string]bool{} // the changed or removed helpers, by funcKey
	for text, nodes := range was.parts {
		for _, n := range nodes[min(len(now.parts[text]), len(nodes)):] {
			fn, ok := n.(*ast.FuncDecl)
			if !ok || !helper(fn) {
				return nil, true, nil
			}
			changed[funcKey(fn)] = true
			for line := was.fset.Position(fn.Pos()).Line; line <= was.fset.Position(fn.End()).Line; line++ {
				helpers[line] = true
			}
		}
	}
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
	for _, n := range added {
		fn, ok := n.(*ast.FuncDecl)
		version := ok && changed[funcKey(fn)] // a changed helper's new version
		if !version && !addition(n, own) {
			return nil, true, nil
		}
	}
	return helpers, false, nil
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
	if g.Tok == token.VAR {
		return false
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
