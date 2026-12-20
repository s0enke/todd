package golang

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/build/constraint"
	"go/doc"
	"go/parser"
	"go/scanner"
	"go/token"
	"reflect"
	"strconv"
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// Shape is src without positions, formatting and the comments Go does not
// act on (#145, Q85). A function's key is its receiver's type and its name
// ("C.Sub"); the n-th init is "init#n". A function's hash covers its
// signature and body, and an example's expected output. The skeleton is the
// package clause, every declaration but functions and imports, and every
// comment Go acts on: a directive (go/ast leaves it out of a comment's
// text: //go:, //line, //export) or a build constraint (//go:build,
// // +build). The imports hold cgo's preamble. A function's Layout is
// where its tokens sit (#1648).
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
				imports.WriteString(preamble(g))
			}
			code(out, d)
			continue
		}
		var body bytes.Buffer
		code(&body, fn)
		key := shapeKey(fn)
		if key == "init" {
			key = "init#" + strconv.Itoa(inits)
			inits++
		}
		s.Funcs[key] = lang.Func{Body: hash(body.Bytes()), Layout: layout(src[fset.Position(fn.Pos()).Offset:fset.Position(fn.End()).Offset]), From: fset.Position(fn.Pos()).Line, To: fset.Position(fn.End()).Line, Implicit: fn.Recv != nil || fn.Name.Name == "init"}
	}
	// go test runs an example with an output comment and compares (Q85).
	for _, ex := range doc.Examples(f) {
		fn := s.Funcs["Example"+ex.Name]
		fn.Body = hash([]byte(fn.Body + "\n" + ex.Output + "\n" + strconv.FormatBool(ex.Unordered) + strconv.FormatBool(ex.EmptyOutput)))
		s.Funcs["Example"+ex.Name] = fn
	}
	for _, g := range f.Comments {
		for _, c := range g.List {
			if directive(c) || constraint.IsPlusBuild(c.Text) {
				skeleton.WriteString(c.Text + "\n")
			}
		}
	}
	s.Skeleton = hash(skeleton.Bytes())
	s.Imports = hash(imports.Bytes())
	return s, nil
}

// shapeKey is fn's key in Shape's Funcs: its name, a method's with its
// receiver's type, generic or not.
func shapeKey(fn *ast.FuncDecl) string {
	key := fn.Name.Name
	if fn.Recv != nil {
		key = recvType(fn.Recv.List[0].Type) + "." + key
	}
	return key
}

var (
	posType      = reflect.TypeFor[token.Pos]()
	commentsType = reflect.TypeFor[*ast.CommentGroup]()
)

// code writes node's syntax tree without positions and comments, so two
// nodes that differ only in formatting or comments write the same. Two
// facts the tree keeps only as a position count: whether a call spreads
// its last argument (f(xs...)) and whether a type is an alias (type T = U).
func code(out *bytes.Buffer, node ast.Node) {
	_ = ast.Fprint(out, nil, node, func(_ string, v reflect.Value) bool { // a buffer write never fails
		return v.Type() != posType && v.Type() != commentsType
	})
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			out.WriteString(strconv.FormatBool(x.Ellipsis.IsValid()))
		case *ast.TypeSpec:
			out.WriteString(strconv.FormatBool(x.Assign.IsValid()))
		}
		return true
	})
}

// directive: go/ast reads c as a directive (//go:, //line, //export):
// between two lines of text it leaves c out of the comment's text, where
// an empty comment stays an empty line.
func directive(c *ast.Comment) bool {
	return (&ast.CommentGroup{List: []*ast.Comment{{Text: "// a"}, c, {Text: "// b"}}}).Text() == "a\nb\n"
}

// preamble is cgo's preamble in g: the comment before an import of "C",
// C code that cgo compiles. As cgo reads it: the import's doc comment, or
// the declaration's when it imports "C" alone.
func preamble(g *ast.GenDecl) string {
	var out strings.Builder
	for _, spec := range g.Specs {
		is := spec.(*ast.ImportSpec)
		doc := is.Doc
		if doc == nil && len(g.Specs) == 1 {
			doc = g.Doc
		}
		if is.Path.Value == `"C"` && doc != nil {
			for _, c := range doc.List {
				out.WriteString(c.Text + "\n")
			}
		}
	}
	return out.String()
}

// Unbuilt: the go tool leaves the file at path out of every build (go help
// packages): it is under a dir named testdata, or its name or a dir's
// starts with _ or . (Q85). path is clean and relative to the root.
func (Go) Unbuilt(path string) bool {
	for _, name := range strings.Split(path, "/") {
		if name == "testdata" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".") {
			return true
		}
	}
	return false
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

// layout is the hash of each token in fn, the source of a function, as
// its kind and its line counted from fn's first line as 1, as go/scanner
// reads them: no comments, no columns, no //line directives (#1648). With
// the kind, no token can change line while each line keeps its count.
func layout(fn []byte) string {
	var s scanner.Scanner
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(fn))
	s.Init(file, fn, nil, 0)
	var lines bytes.Buffer
	for {
		pos, tok, _ := s.Scan()
		if tok == token.EOF {
			return hash(lines.Bytes())
		}
		lines.WriteString(tok.String() + strconv.Itoa(file.PositionFor(pos, false).Line) + " ")
	}
}

func hash(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
