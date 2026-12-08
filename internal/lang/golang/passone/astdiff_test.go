package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"testing"
)

// exprOf parses src as the value of a package-level var and returns its
// expression, for the structural-diff tests. Each call uses its own file set,
// so two parses of the same source hold different positions.
func exprOf(t *testing.T, src string) ast.Expr {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n\nvar _ = "+src+"\n", 0)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return f.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
}

// stmtOf parses src as the single statement of a function body and returns it.
func stmtOf(t *testing.T, src string) ast.Stmt {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n\nfunc _() {\n"+src+"\n}\n", 0)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return f.Decls[0].(*ast.FuncDecl).Body.List[0]
}

// declOf parses src as the first declaration of a file and returns it.
func declOf(t *testing.T, src string) ast.Decl {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", "package p\n\n"+src+"\n", 0)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return f.Decls[0]
}

// fileOf parses a whole file, for the sitePath tests.
func fileOf(t *testing.T, src string) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	return f
}

// skipField ignores positions and the comment, scope, resolution and file-span
// fields, and nothing else.
func TestSkipField(t *testing.T) {
	field := func(x any, name string) reflect.StructField {
		f, ok := reflect.TypeOf(x).FieldByName(name)
		if !ok {
			t.Fatalf("%T has no field %q", x, name)
		}
		return f
	}
	for _, tc := range []struct {
		field reflect.StructField
		want  bool
	}{
		{field(ast.Ident{}, "NamePos"), true}, // a token.Pos
		{field(ast.File{}, "FileStart"), true},
		{field(ast.File{}, "FileEnd"), true},
		{field(ast.Ident{}, "Obj"), true},
		{field(ast.File{}, "Scope"), true},
		{field(ast.File{}, "Doc"), true},
		{field(ast.Field{}, "Comment"), true},
		{field(ast.File{}, "Comments"), true},
		{field(ast.File{}, "Unresolved"), true},
		{field(ast.File{}, "Imports"), true},
		{field(ast.File{}, "GoVersion"), true},
		{field(ast.Ident{}, "Name"), false},   // a plain leaf
		{field(ast.File{}, "Name"), false},     // a node child
		{field(ast.BinaryExpr{}, "Op"), false}, // an operator token
	} {
		if got := skipField(tc.field); got != tc.want {
			t.Errorf("skipField(%s) = %v, want %v", tc.field.Name, got, tc.want)
		}
	}
}

// equal is structural equality ignoring positions.
func TestEqual(t *testing.T) {
	eq := func(a, b ast.Node) bool { return equal(reflect.ValueOf(a), reflect.ValueOf(b)) }
	t.Run("same shape at different positions", func(t *testing.T) {
		if !eq(exprOf(t, "a > b"), exprOf(t, "a > b")) {
			t.Error("the same expression parsed twice is not equal")
		}
	})
	t.Run("a differing operator", func(t *testing.T) {
		if eq(exprOf(t, "a > b"), exprOf(t, "a >= b")) {
			t.Error("expressions with different operators are equal")
		}
	})
	t.Run("a differing leaf in the first field", func(t *testing.T) {
		if eq(exprOf(t, "a > b"), exprOf(t, "c > b")) {
			t.Error("expressions with different left operands are equal")
		}
	})
	t.Run("an interface child of a different node type", func(t *testing.T) {
		// return's result is an ast.Expr field: an identifier against a literal
		// differs at the interface, not by recursing into mismatched structs.
		if eq(stmtOf(t, "return a"), stmtOf(t, "return 1")) {
			t.Error("a returned identifier and a returned literal are equal")
		}
	})
	t.Run("a nil interface child against a set one", func(t *testing.T) {
		if eq(stmtOf(t, "if c {\n}"), stmtOf(t, "if c {\n} else {\n}")) {
			t.Error("an if with and without an else are equal")
		}
	})
	t.Run("a set interface child against a nil one", func(t *testing.T) {
		if eq(stmtOf(t, "if c {\n} else {\n}"), stmtOf(t, "if c {\n}")) {
			t.Error("an if with and without an else are equal, reversed")
		}
	})
	t.Run("two nil interface children", func(t *testing.T) {
		if !eq(stmtOf(t, "if c {\n}"), stmtOf(t, "if c {\n}")) {
			t.Error("two ifs with no else are not equal")
		}
	})
	t.Run("a nil pointer child against a set one", func(t *testing.T) {
		// a func has a nil Recv, a method a set one: a concrete-pointer field.
		if eq(declOf(t, "func f() {}"), declOf(t, "func (r R) f() {}")) {
			t.Error("a function and a method are equal")
		}
	})
	t.Run("a set pointer child against a nil one", func(t *testing.T) {
		if eq(declOf(t, "func (r R) f() {}"), declOf(t, "func f() {}")) {
			t.Error("a function and a method are equal, reversed")
		}
	})
	t.Run("a differing slice element", func(t *testing.T) {
		if eq(exprOf(t, "f(a, b)"), exprOf(t, "f(c, b)")) {
			t.Error("calls with a different first argument are equal")
		}
	})
	t.Run("a differing slice length", func(t *testing.T) {
		if eq(exprOf(t, "f(a)"), exprOf(t, "f(a, b)")) {
			t.Error("calls with different argument counts are equal")
		}
	})
}

// diffChildren are the differing node children, or own when the node holds the
// difference itself.
func TestDiffChildren(t *testing.T) {
	dc := func(a, b ast.Node) ([]pair, bool) {
		return diffChildren(reflect.ValueOf(a), reflect.ValueOf(b))
	}
	t.Run("a non-node field differs", func(t *testing.T) {
		diffs, own := dc(exprOf(t, "a > b"), exprOf(t, "a >= b"))
		if !own || diffs != nil {
			t.Errorf("diffChildren = %v, own %v; want nil, true", diffs, own)
		}
	})
	t.Run("the first node child differs", func(t *testing.T) {
		diffs, own := dc(exprOf(t, "a > b"), exprOf(t, "c > b"))
		if own || len(diffs) != 1 {
			t.Fatalf("diffChildren = %v, own %v; want one diff, false", diffs, own)
		}
		if diffs[0].a.(*ast.Ident).Name != "a" || diffs[0].b.(*ast.Ident).Name != "c" {
			t.Errorf("diff = %v; want the a/c operands", diffs[0])
		}
	})
	t.Run("a child list of a different length", func(t *testing.T) {
		diffs, own := dc(exprOf(t, "f(a)"), exprOf(t, "f(a, b)"))
		if !own || diffs != nil {
			t.Errorf("diffChildren = %v, own %v; want nil, true", diffs, own)
		}
	})
	t.Run("the first list element differs", func(t *testing.T) {
		diffs, own := dc(exprOf(t, "f(a, b)"), exprOf(t, "f(c, b)"))
		if own || len(diffs) != 1 {
			t.Fatalf("diffChildren = %v, own %v; want one diff, false", diffs, own)
		}
		if diffs[0].a.(*ast.Ident).Name != "a" {
			t.Errorf("diff = %v; want the first argument", diffs[0])
		}
	})
	t.Run("a nil node child against a set one", func(t *testing.T) {
		diffs, own := dc(stmtOf(t, "if c {\n}"), stmtOf(t, "if c {\n} else {\n}"))
		if !own || diffs != nil {
			t.Errorf("diffChildren = %v, own %v; want nil, true", diffs, own)
		}
	})
	t.Run("a both-nil node child before a differing one", func(t *testing.T) {
		// both ifs have a nil Init, which the walk skips, and then a differing
		// Cond: the skip must go on to the next field, not stop the walk.
		diffs, own := dc(stmtOf(t, "if c {\n}"), stmtOf(t, "if d {\n}"))
		if own || len(diffs) != 1 {
			t.Fatalf("diffChildren = %v, own %v; want one diff, false", diffs, own)
		}
		if diffs[0].a.(*ast.Ident).Name != "c" {
			t.Errorf("diff = %v; want the condition", diffs[0])
		}
	})
	t.Run("a set node child against a nil one", func(t *testing.T) {
		diffs, own := dc(stmtOf(t, "if c {\n} else {\n}"), stmtOf(t, "if c {\n}"))
		if !own || diffs != nil {
			t.Errorf("diffChildren = %v, own %v; want nil, true", diffs, own)
		}
	})
	t.Run("two equal nodes", func(t *testing.T) {
		diffs, own := dc(exprOf(t, "a > b"), exprOf(t, "a > b"))
		if own || len(diffs) != 0 {
			t.Errorf("diffChildren = %v, own %v; want no diffs, false", diffs, own)
		}
	})
}

// sitePath descends through each single differing child to the deepest pair
// that still holds every difference.
func TestSitePath(t *testing.T) {
	t.Run("descends to the differing leaf", func(t *testing.T) {
		a := fileOf(t, "package p\n\nfunc f(a, b int) bool { return a > b }\n")
		b := fileOf(t, "package p\n\nfunc f(a, b int) bool { return a >= b }\n")
		path := sitePath(a, b)
		if len(path) < 2 {
			t.Fatalf("path length %d; want a descent", len(path))
		}
		deep := path[len(path)-1]
		if _, ok := deep.a.(*ast.BinaryExpr); !ok {
			t.Errorf("deepest a = %T; want *ast.BinaryExpr", deep.a)
		}
		if deep.a.(*ast.BinaryExpr).Op != token.GTR || deep.b.(*ast.BinaryExpr).Op != token.GEQ {
			t.Errorf("deepest pair = %v/%v; want the > and >= expressions", deep.a, deep.b)
		}
	})
	t.Run("stops where two children differ", func(t *testing.T) {
		a := fileOf(t, "package p\n\nfunc f(a, b int) { x := a; y := b; _, _ = x, y }\n")
		b := fileOf(t, "package p\n\nfunc f(a, b int) { x := b; y := a; _, _ = x, y }\n")
		path := sitePath(a, b)
		deep := path[len(path)-1]
		if _, ok := deep.a.(*ast.BlockStmt); !ok {
			t.Errorf("deepest a = %T; want the *ast.BlockStmt that holds the two changes", deep.a)
		}
	})
	t.Run("stops where a list length differs", func(t *testing.T) {
		a := fileOf(t, "package p\n\nvar x = 1\n")
		b := fileOf(t, "package p\n\nvar x = 1\nvar y = 2\n")
		path := sitePath(a, b)
		if len(path) != 1 {
			t.Fatalf("path length %d; want just the file pair", len(path))
		}
		if _, ok := path[0].a.(*ast.File); !ok {
			t.Errorf("only pair a = %T; want *ast.File", path[0].a)
		}
	})
	t.Run("stops where the child types diverge", func(t *testing.T) {
		a := fileOf(t, "package p\n\nfunc f() int { return g() }\n")
		b := fileOf(t, "package p\n\nfunc f() int { return 1 }\n")
		path := sitePath(a, b)
		deep := path[len(path)-1]
		if _, ok := deep.a.(*ast.CallExpr); !ok {
			t.Errorf("deepest a = %T; want the *ast.CallExpr the diff descended to", deep.a)
		}
		if _, ok := deep.b.(*ast.BasicLit); !ok {
			t.Errorf("deepest b = %T; want the *ast.BasicLit of the changed result", deep.b)
		}
	})
}
