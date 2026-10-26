package golang

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Shape is src without positions and formatting (#145). A function's key is
// its receiver's type and its name ("C.Sub"); the n-th init is "init#n".
// A function's hash covers its signature and body. The skeleton is the
// package clause, every declaration but functions (comments left out), and
// the //go: directives.
func (Go) Shape(src []byte) (lang.Shape, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, parser.SkipObjectResolution|parser.ParseComments)
	if err != nil {
		return lang.Shape{}, err
	}
	s := lang.Shape{Funcs: map[string]lang.Func{}}
	var skeleton, imports bytes.Buffer
	skeleton.WriteString("package " + f.Name.Name + "\n")
	inits := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			out := &skeleton
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
				out = &imports
			}
			if err := format.Node(out, fset, d); err != nil {
				return lang.Shape{}, err
			}
			continue
		}
		var body bytes.Buffer
		decl := *fn
		decl.Doc = nil
		if err := format.Node(&body, fset, &decl); err != nil {
			return lang.Shape{}, err
		}
		key := fn.Name.Name
		if fn.Recv != nil {
			key = recvType(fn.Recv.List[0].Type) + "." + key
		}
		if key == "init" {
			key = "init#" + strconv.Itoa(inits)
			inits++
		}
		s.Funcs[key] = lang.Func{Body: hash(body.Bytes()), From: fset.Position(fn.Pos()).Line, To: fset.Position(fn.End()).Line, Implicit: fn.Recv != nil || fn.Name.Name == "init"}
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") {
				skeleton.WriteString(c.Text + "\n")
			}
		}
	}
	s.Skeleton = hash(skeleton.Bytes())
	s.Imports = hash(imports.Bytes())
	return s, nil
}

// recvType is the name of a receiver's type: T for *T, T[K] and T[K, V].
func recvType(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.StarExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.IndexListExpr:
			e = x.X
		default:
			return e.(*ast.Ident).Name
		}
	}
}

func hash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
