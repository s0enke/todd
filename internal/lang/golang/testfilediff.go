package golang

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// TestFileDiff is the diff of two versions of a _test.go file by Shape's
// rule for "the same" (Q85, #1582), with the directives of a declaration as
// part of it. What is next to the functions is as TestFileEdit says, on the
// parts by that rule.
func (Go) TestFileDiff(old, new []byte) (lang.TestFileDiff, error) {
	old, new, deleted := sides(old, new)
	was, err1 := testFileByCode(old)
	now, err2 := testFileByCode(new)
	if err := errors.Join(err1, err2); err != nil {
		return lang.TestFileDiff{}, err
	}
	e, _ := editBetween(old, new, was.nonTest, now.nonTest, deleted) // both parse
	if e.Other {
		return lang.TestFileDiff{Whole: true}, nil
	}
	d := lang.TestFileDiff{Decls: e.Decls}
	all := maps.Clone(now.funcs)
	maps.Copy(all, was.funcs)
	for _, name := range slices.Sorted(maps.Keys(all)) {
		before, had := was.funcs[name]
		after, has := now.funcs[name]
		f := lang.FuncChange{Name: name, Test: all[name].test, From: before.from, To: before.to}
		switch {
		case !had:
			f.Change = lang.Added
		case !has:
			f.Change = lang.Deleted
		case before.code != after.code:
			f.Change = lang.Changed
		}
		d.Funcs = append(d.Funcs, f)
	}
	return d, nil
}

// codeFile is a _test.go file by code: its functions by shapeKey, and its
// nonTest with parts by their code in place of their text.
type codeFile struct {
	nonTest
	funcs map[string]codeFunc
}

type codeFunc struct {
	test     bool
	code     string
	from, to int
}

// testFileByCode reads src as a codeFile. An error: src does not parse, or
// two of its functions have one name; Go permits that of init and _ alone.
func testFileByCode(src []byte) (codeFile, error) {
	n, err := nonTestParts(src)
	if err != nil {
		return codeFile{}, err
	}
	shape, _ := Go{}.Shape(src) // src parses
	codeOf := func(node ast.Node) string {
		var b bytes.Buffer
		code(&b, node)
		if fn, ok := node.(*ast.FuncDecl); ok {
			b.WriteString(shape.Funcs[shapeKey(fn)].Body) // an example's output counts
		}
		for _, g := range n.comments.Filter(node).Comments() {
			for _, c := range g.List {
				if acts(c) {
					b.WriteString("\n" + c.Text)
				}
			}
		}
		return b.String()
	}
	parts := map[string][]ast.Node{}
	add := func(key string, node ast.Node) { parts[key] = append(parts[key], node) }
	for text, nodes := range n.parts {
		for _, node := range nodes {
			switch c := node.(type) {
			case nil: // the package clause
				add(text, node)
			case *ast.Comment: // a free one
				if acts(c) {
					add(text, node)
				}
			default:
				add(codeOf(node), node)
			}
		}
	}
	n.parts = parts
	funcs := map[string]codeFunc{}
	for _, d := range n.file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := shapeKey(fn)
		if _, twice := funcs[name]; twice && name != "init" && name != "_" {
			return codeFile{}, fmt.Errorf("%s is declared twice", name)
		}
		funcs[name] = codeFunc{isTest(fn), codeOf(fn), n.fset.Position(fn.Pos()).Line, n.fset.Position(fn.End()).Line}
	}
	return codeFile{n, funcs}, nil
}

// acts says whether Go acts on the comment c, by Shape's rule.
func acts(c *ast.Comment) bool {
	return directed(&ast.CommentGroup{List: []*ast.Comment{c}})
}
