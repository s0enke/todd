package main

import (
	"go/ast"
	"go/token"
	"reflect"
)

// pair is a node of the original file with the node at the same place in a
// mutant's overlay; the diff walks the two trees in step, one pair at a time.
type pair struct{ a, b ast.Node }

var posType = reflect.TypeOf(token.NoPos)
var nodeType = reflect.TypeOf((*ast.Node)(nil)).Elem()

// skipField is true for a struct field the diff ignores. Every token.Pos is a
// position, which the overlay shifts by construction. The named fields hold
// comments (Doc, Comment, Comments), name resolution (Obj, Scope, Unresolved),
// and the file's import list (Imports) and language version (GoVersion); none
// names a difference the mutant made to the code.
func skipField(f reflect.StructField) bool {
	switch f.Name {
	case "Obj", "Scope", "Unresolved", "Doc", "Comment", "Comments", "Imports", "GoVersion":
		return true
	}
	return f.Type == posType
}

// equal is the structural equality of two AST values of the same type, ignoring
// positions and the skipped fields: the same leaves and equal children in the
// same shape, wherever the two sit in their files. It recurses through pointers
// and interfaces, compares each unskipped struct field, matches slices element
// by element, and falls back to == for a leaf.
func equal(a, b reflect.Value) bool {
	switch a.Kind() {
	case reflect.Interface:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		if a.Elem().Type() != b.Elem().Type() {
			return false
		}
		return equal(a.Elem(), b.Elem())
	case reflect.Pointer:
		if a.IsNil() || b.IsNil() {
			return a.IsNil() == b.IsNil()
		}
		return equal(a.Elem(), b.Elem())
	case reflect.Struct:
		for i := 0; i < a.NumField(); i++ {
			if skipField(a.Type().Field(i)) {
				continue
			}
			if !equal(a.Field(i), b.Field(i)) {
				return false
			}
		}
		return true
	case reflect.Slice:
		if a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !equal(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	default:
		return a.Interface() == b.Interface()
	}
}

// diffChildren walks the two nodes' fields in step. It returns own when the
// node itself holds the difference: a non-node field that differs, a node child
// present on one side only, or a child list of a different length. Otherwise it
// returns the node children that differ, each as a pair, and own false. Every
// non-skipped slice field in go/ast is a slice of nodes, so a slice field is
// always a child list.
func diffChildren(a, b reflect.Value) (diffs []pair, own bool) {
	av, bv := a.Elem(), b.Elem()
	for i := 0; i < av.NumField(); i++ {
		f := av.Type().Field(i)
		if skipField(f) {
			continue
		}
		x, y := av.Field(i), bv.Field(i)
		switch {
		case f.Type.Implements(nodeType):
			if x.IsNil() || y.IsNil() {
				if x.IsNil() != y.IsNil() {
					return nil, true
				}
			} else if !equal(x, y) {
				diffs = append(diffs, pair{x.Interface().(ast.Node), y.Interface().(ast.Node)})
			}
		case f.Type.Kind() == reflect.Slice:
			if x.Len() != y.Len() {
				return nil, true
			}
			for j := 0; j < x.Len(); j++ {
				xe, ye := x.Index(j), y.Index(j)
				if !equal(xe, ye) {
					diffs = append(diffs, pair{xe.Interface().(ast.Node), ye.Interface().(ast.Node)})
				}
			}
		default:
			if !equal(x, y) {
				return nil, true
			}
		}
	}
	return diffs, false
}

// sitePath is the chain of pairs from the two files down to the deepest pair
// that still holds every difference. It descends while exactly one node child
// differs and both sides have the same type; it stops at the node that owns the
// change, that holds two or more differing children, or whose two sides diverge
// in type.
//
// mutago's report gives the enclosing node's range for these mutants (the whole
// block for a statement/remove), so the site comes from walking the trees here.
func sitePath(a, b ast.Node) []pair {
	path := []pair{{a, b}}
	for {
		cur := path[len(path)-1]
		av, bv := reflect.ValueOf(cur.a), reflect.ValueOf(cur.b)
		if av.Type() != bv.Type() {
			return path
		}
		diffs, own := diffChildren(av, bv)
		if own || len(diffs) != 1 {
			return path
		}
		path = append(path, diffs[0])
	}
}
