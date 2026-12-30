package golang

import (
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"slices"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Decls splits everything in a _test.go file but its Test functions into
// declarations (Q90): the package clause, each import, each other
// declaration with its doc comment, and each comment outside them.
// Removable is what a leftover use of fails to compile: not a var, init,
// TestMain, a method or a blank import, nor what holds a directive.
// Addable is what TestFileEdit's addition lets in (Q95), with the types
// the file declares (Type) as its own: a method only on one of them, no
// Example or Fuzz function, which go test runs, nor what holds a
// directive. A new file's package clause is addable. Each carries its kind
// (its keyword, or directive for a comment that holds one) and the lines
// of its source (#1441).
func (Go) Decls(src []byte) ([]lang.Decl, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	lines := func(start, end token.Pos) [2]int { return [2]int{fset.Position(start).Line, fset.Position(end).Line} }
	decls := []lang.Decl{{Source: "package " + f.Name.Name, Removable: true, Addable: true, Lines: lines(f.Package, f.Name.End())}}
	var spans [][2]token.Pos // the code each comment inside belongs to
	span := func(doc *ast.CommentGroup, n ast.Node) (string, [2]int) {
		start := n.Pos()
		if doc != nil {
			start = doc.Pos()
		}
		spans = append(spans, [2]token.Pos{start, n.End()})
		return string(src[fset.Position(start).Offset:fset.Position(n.End()).Offset]), lines(start, n.End())
	}
	own := typesOf(f.Decls)
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			text, at := span(d.Doc, d)
			if !isTest(d) {
				decls = append(decls, lang.Decl{Kind: token.FUNC.String(), Lines: at, Source: text, Removable: d.Recv == nil && d.Name.Name != "init" && d.Name.Name != "TestMain" && !directed(d.Doc), Addable: helper(d) && addition(d, own) && !directed(d.Doc), Receiver: method(d), Func: declKey(d)})
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				for _, s := range d.Specs {
					s := s.(*ast.ImportSpec)
					path, _ := strconv.Unquote(s.Path.Value) // the parser read it as a string
					text, at := span(s.Doc, s)
					decls = append(decls, lang.Decl{Kind: token.IMPORT.String(), Lines: at, Source: text, Removable: s.Name == nil || s.Name.Name != "_", Addable: addition(s, nil) && !directed(s.Doc), Import: path})
				}
			} else {
				text, at := span(d.Doc, d)
				decls = append(decls, lang.Decl{Kind: d.Tok.String(), Lines: at, Source: text, Removable: d.Tok != token.VAR && !directed(d.Doc), Addable: addition(d, nil) && !directed(d.Doc), Type: declares(d), Names: strings.Join(namesOf(d), " ")})
			}
		}
	}
	for _, g := range f.Comments {
		if !slices.ContainsFunc(spans, func(s [2]token.Pos) bool { return s[0] <= g.Pos() && g.Pos() < s[1] }) {
			kind := ""
			if directed(g) {
				kind = "directive"
			}
			decls = append(decls, lang.Decl{Kind: kind, Lines: lines(g.Pos(), g.End()), Source: string(src[fset.Position(g.Pos()).Offset:fset.Position(g.End()).Offset]), Removable: !directed(g), Addable: !directed(g)})
		}
	}
	return decls, nil
}

// namesOf are the names that g, a const, var or type declaration, declares,
// in order: its keys in the bindings (#2231).
func namesOf(g *ast.GenDecl) []string {
	var names []string
	for _, s := range g.Specs {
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

// typesOf are the types ds declare, as declares tells them.
func typesOf(ds []ast.Decl) map[string]bool {
	own := map[string]bool{}
	for _, d := range ds {
		if t := declares(d); t != "" {
			own[t] = true
		}
	}
	return own
}

// method is the type of fn's receiver; "" for a function or a generic
// receiver.
func method(fn *ast.FuncDecl) string {
	if fn.Recv == nil {
		return ""
	}
	return receiver(fn.Recv.List[0].Type)
}

// declares is the type d declares, the only one it declares and not an
// alias, which adds no type; "" for none.
func declares(d ast.Decl) string {
	g, ok := d.(*ast.GenDecl)
	if !ok || len(g.Specs) != 1 {
		return ""
	}
	s, ok := g.Specs[0].(*ast.TypeSpec)
	if !ok || s.Assign != 0 {
		return ""
	}
	return s.Name.Name
}

// directed says whether g holds a directive or a // +build line.
func directed(g *ast.CommentGroup) bool {
	return g != nil && slices.ContainsFunc(g.List, func(c *ast.Comment) bool { return directive(c) || constraint.IsPlusBuild(c.Text) })
}

// declKey is fn's key in Shape's Funcs, or "" for init and a directed
// function: they are compared whole, never matched by key (#764).
func declKey(fn *ast.FuncDecl) string {
	if fn.Name.Name == "init" || directed(fn.Doc) {
		return ""
	}
	return shapeKey(fn)
}
