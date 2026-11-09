package golang

import (
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"strings"
)

// OnlyAdds: the edit from old to new keeps everything in a _test.go file but
// its Test functions and only adds declarations no old test can use (#298):
// functions, types, consts, imports and methods of an added type. What runs
// before the tests (var, init, TestMain), changes how the file builds (//go:
// comments, blank and dot imports), shadows a predeclared name or gives an
// old type a method is not such an addition, nor is a change to an old
// declaration or group of them.
func (Go) OnlyAdds(old, new []byte) (bool, error) {
	was, err := nonTestParts(old)
	if err != nil {
		return false, err
	}
	now, err := nonTestParts(new)
	if err != nil {
		return false, err
	}
	for text, nodes := range was {
		if len(now[text]) < len(nodes) {
			return false, nil
		}
	}
	var added []ast.Node
	own := map[string]bool{} // the added types
	for text, nodes := range now {
		for _, n := range nodes[len(was[text]):] {
			added = append(added, n)
			if g, ok := n.(*ast.GenDecl); ok && g.Tok == token.TYPE {
				for _, s := range g.Specs {
					own[s.(*ast.TypeSpec).Name.Name] = true
				}
			}
		}
	}
	for _, n := range added {
		if !addition(n, own) {
			return false, nil
		}
	}
	return true, nil
}

// nonTestParts are the parts of a _test.go file but its tests, by their
// text: the package clause (no node), each import, each other declaration
// and each comment that belongs to none of the tests.
func nonTestParts(src []byte) (map[string][]ast.Node, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	parts := map[string][]ast.Node{"package " + f.Name.Name: {nil}}
	add := func(n ast.Node) {
		var b strings.Builder
		_ = printer.Fprint(&b, fset, n) // a parsed node prints
		parts[b.String()] = append(parts[b.String()], n)
	}
	comments := ast.NewCommentMap(fset, f, f.Comments)
	inTest := map[*ast.CommentGroup]bool{}
	for _, d := range f.Decls {
		if isTest(d) {
			for _, g := range comments.Filter(d).Comments() {
				inTest[g] = true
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
			if !inTest[g] {
				parts[c.Text] = append(parts[c.Text], c)
			}
		}
	}
	return parts, nil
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
