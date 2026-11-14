package golang

import (
	"go/ast"
	"go/build/constraint"
	"go/parser"
	"go/token"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// Decls splits everything in a _test.go file but its Test functions into
// declarations (Q90): the package clause, each import, each other
// declaration with its doc comment, and each comment outside them.
// Removable is what a leftover use of fails to compile: not a var, init,
// TestMain, a method or a blank import, nor what holds a directive.
func (Go) Decls(src []byte) ([]lang.Decl, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return nil, err
	}
	decls := []lang.Decl{{Source: "package " + f.Name.Name, Removable: true}}
	var spans [][2]token.Pos // the code each comment inside belongs to
	span := func(doc *ast.CommentGroup, n ast.Node) string {
		start := n.Pos()
		if doc != nil {
			start = doc.Pos()
		}
		spans = append(spans, [2]token.Pos{start, n.End()})
		return string(src[fset.Position(start).Offset:fset.Position(n.End()).Offset])
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			text := span(d.Doc, d)
			if !isTest(d) {
				decls = append(decls, lang.Decl{Source: text, Removable: d.Recv == nil && d.Name.Name != "init" && d.Name.Name != "TestMain" && !directed(d.Doc)})
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				for _, s := range d.Specs {
					s := s.(*ast.ImportSpec)
					decls = append(decls, lang.Decl{Source: span(s.Doc, s), Removable: s.Name == nil || s.Name.Name != "_"})
				}
			} else {
				decls = append(decls, lang.Decl{Source: span(d.Doc, d), Removable: d.Tok != token.VAR && !directed(d.Doc)})
			}
		}
	}
	for _, g := range f.Comments {
		if !slices.ContainsFunc(spans, func(s [2]token.Pos) bool { return s[0] <= g.Pos() && g.Pos() < s[1] }) {
			decls = append(decls, lang.Decl{Source: string(src[fset.Position(g.Pos()).Offset:fset.Position(g.End()).Offset]), Removable: !directed(g)})
		}
	}
	return decls, nil
}

// directed says whether g holds a directive or a // +build line.
func directed(g *ast.CommentGroup) bool {
	return g != nil && slices.ContainsFunc(g.List, func(c *ast.Comment) bool { return directive(c) || constraint.IsPlusBuild(c.Text) })
}
