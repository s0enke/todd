package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

// render wraps each mutant's site in a run-time switch on toddMutant, keeping
// the original as the default. An expression site becomes a called closure
// that returns the mutated value for its case and the original otherwise; a
// statement, block or clause site becomes an if/else, with the block and
// clause kinds set off by their own newlines. Two mutants on one site share
// one switch; sites at different places each get their own, in source order.
func TestRender(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		sites []*site
		want  string
	}{
		{
			name:  "expr",
			src:   "x := a > b\n",
			sites: []*site{{n: 1, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a <= b"}},
			want:  "x := func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\n}\nreturn a > b\n}()\n",
		},
		{
			name: "expr two mutants on one site",
			src:  "x := a > b\n",
			sites: []*site{
				{n: 1, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a <= b"},
				{n: 2, kind: "expr", start: 5, end: 10, typ: "bool", mutated: "a >= b"},
			},
			want: "x := func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\ncase 2:\nreturn a >= b\n}\nreturn a > b\n}()\n",
		},
		{
			name:  "stmt",
			src:   "\ts++\n",
			sites: []*site{{n: 3, kind: "stmt", start: 1, end: 4, mutated: "s--"}},
			want:  "\tif toddMutant == 3 {\ns--\n} else {\ns++\n}\n",
		},
		{
			name: "stmt two mutants on one site",
			src:  "\ts++\n",
			sites: []*site{
				{n: 3, kind: "stmt", start: 1, end: 4, mutated: "s--"},
				{n: 5, kind: "stmt", start: 1, end: 4, mutated: "s += 2"},
			},
			want: "\tif toddMutant == 3 {\ns--\n} else if toddMutant == 5 {\ns += 2\n} else {\ns++\n}\n",
		},
		{
			name:  "block",
			src:   "{x}",
			sites: []*site{{n: 4, kind: "block", start: 1, end: 2, mutated: "y"}},
			want:  "{\nif toddMutant == 4 {\ny\n} else {\nx\n}\n}",
		},
		{
			name: "two sites in source order",
			src:  "a > b; c < d\n",
			sites: []*site{
				{n: 1, kind: "expr", start: 0, end: 5, typ: "bool", mutated: "a <= b"},
				{n: 2, kind: "expr", start: 7, end: 12, typ: "bool", mutated: "c <= d"},
			},
			want: "func() bool {\nswitch toddMutant {\ncase 1:\nreturn a <= b\n}\nreturn a > b\n}()" +
				"; " + "func() bool {\nswitch toddMutant {\ncase 2:\nreturn c <= d\n}\nreturn c < d\n}()" + "\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render([]byte(tc.src), 0, len(tc.src), groupsOf(tc.sites))
			if got != tc.want {
				t.Errorf("render =\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}

// trim is the common prefix length and common suffix length of a and b, the
// suffix capped so prefix and suffix do not overlap in either. The changed
// range is a[p : len(a)-s] against b[p : len(b)-s]: a comparison operator
// change trims to an empty range at the operator, a whole-token change trims
// to nothing common, and an insertion or deletion trims to one side empty.
func TestTrim(t *testing.T) {
	for _, tc := range []struct {
		name, a, b string
		p, s       int
	}{
		{"operator insertion", "a > b", "a >= b", 3, 2},
		{"whole token", "1", "2", 0, 0},
		{"prefix consumes the shorter b", "xxx", "xx", 2, 0},
		{"suffix capped by the shorter a", "xx", "xxx", 2, 0},
		{"both ends common", "a>b", "a<b", 1, 1},
		{"common suffix only", "xb", "yb", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, s := trim([]byte(tc.a), []byte(tc.b))
			if p != tc.p || s != tc.s {
				t.Errorf("trim(%q, %q) = %d, %d; want %d, %d", tc.a, tc.b, p, s, tc.p, tc.s)
			}
		})
	}
}

// innermost is the smallest node of the original file whose byte range holds
// the whole changed range [lo, hi): a comparison's operator change lands on
// the binary expression, a literal's change on the literal, and c++ turned
// into an assignment on the increment statement.
func TestInnermost(t *testing.T) {
	for _, tc := range []struct{ name, orig, mut, want string }{
		{"comparison", "package p\n\nfunc f(a, b int) bool { return a > b }\n", "package p\n\nfunc f(a, b int) bool { return a >= b }\n", "*ast.BinaryExpr"},
		{"literal", "package p\n\nfunc f() int { return 1 }\n", "package p\n\nfunc f() int { return 2 }\n", "*ast.BasicLit"},
		{"increment", "package p\n\nfunc f() { c := 0; c++ }\n", "package p\n\nfunc f() { c := 0; _ = c }\n", "*ast.IncDecStmt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, fset := parseFile(t, tc.orig)
			p, s := trim([]byte(tc.orig), []byte(tc.mut))
			got := fmt.Sprintf("%T", innermost(f, p, len(tc.orig)-s, fset))
			if got != tc.want {
				t.Errorf("innermost = %s, want %s", got, tc.want)
			}
		})
	}
}

// parseFile is src parsed, with its file set for byte offsets.
func parseFile(t *testing.T, src string) (*ast.File, *token.FileSet) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f, fset
}

// isBool is true for a syntactically boolean expression: a comparison or
// logical binary expression, or a negation. The planner switches such an
// expression without types, since its closure returns bool.
func TestIsBool(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{"a > b", true},
		{"a == b", true},
		{"a && b", true},
		{"a || b", true},
		{"!x", true},
		{"a + b", false},
		{"a * b", false},
		{"x", false},
		{"-x", false},
		{"1", false},
	} {
		t.Run(tc.expr, func(t *testing.T) {
			e, err := parser.ParseExpr(tc.expr)
			if err != nil {
				t.Fatal(err)
			}
			if got := isBool(e); got != tc.want {
				t.Errorf("isBool(%q) = %v, want %v", tc.expr, got, tc.want)
			}
		})
	}
}

// inBoolContext is true for an expression the language forces to bool whatever
// its own syntax: the condition of an if or for, or an operand of &&, || or !.
// The planner switches such a site without types. An operand of another
// operator, or the value of an assignment, is not in a bool context.
func TestInBoolContext(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		pick func(*ast.File) ast.Node
		want bool
	}{
		{"if condition", "package p\nfunc f() { if g() { h() } }\n", func(f *ast.File) ast.Node { return first[*ast.IfStmt](f).Cond }, true},
		{"for condition", "package p\nfunc f() { for g() { h() } }\n", func(f *ast.File) ast.Node { return first[*ast.ForStmt](f).Cond }, true},
		{"and operand", "package p\nfunc f() { _ = g() && h() }\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f).X }, true},
		{"or operand", "package p\nfunc f() { _ = g() || h() }\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f).Y }, true},
		{"not operand", "package p\nfunc f() { _ = !g() }\n", func(f *ast.File) ast.Node { return first[*ast.UnaryExpr](f).X }, true},
		{"other operator operand", "package p\nfunc f() { _ = g() + h() }\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f).X }, false},
		{"other unary operand", "package p\nfunc f() { _ = -g() }\n", func(f *ast.File) ast.Node { return first[*ast.UnaryExpr](f).X }, false},
		{"assignment value", "package p\nfunc f() { x := g(); _ = x }\n", func(f *ast.File) ast.Node { return first[*ast.AssignStmt](f).Rhs[0] }, false},
		{"unrelated to a logical operator", "package p\nfunc f() { _ = g() && h(); _ = 1 }\n", func(f *ast.File) ast.Node { return first[*ast.BasicLit](f) }, false},
		{"unrelated to a negation", "package p\nfunc f() { _ = !g(); _ = 1 }\n", func(f *ast.File) ast.Node { return first[*ast.BasicLit](f) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.src)
			if got := inBoolContext(file, tc.pick(file)); got != tc.want {
				t.Errorf("inBoolContext = %v, want %v", got, tc.want)
			}
		})
	}
}

// switchableStmt is true for a statement the planner can wrap in an if/else on
// toddMutant: a plain statement or a non-defining assignment. A short variable
// declaration, a declaration, a label, or a block or clause is not switchable
// — wrapping it would move a binding's scope or break its role — so it falls
// back to its own overlay build. A statement switches only where the grammar
// takes a statement list — a block, case or comm-clause body — so a statement
// in a for, if, switch, type-switch or select header slot, or a labeled
// statement's body, is not switchable either: the slot holds a simple
// statement, which the if/else the switch wraps it in is not.
func TestSwitchableStmt(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		pick func(*ast.File) ast.Stmt
		want bool
	}{
		{"expression statement", "package p\nfunc f() { g() }\n", func(f *ast.File) ast.Stmt { return first[*ast.ExprStmt](f) }, true},
		{"increment", "package p\nfunc f() { c++ }\n", func(f *ast.File) ast.Stmt { return first[*ast.IncDecStmt](f) }, true},
		{"assignment", "package p\nfunc f() { x = 1 }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, true},
		{"short declaration", "package p\nfunc f() { x := 1; _ = x }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"declaration", "package p\nfunc f() { var x int; _ = x }\n", func(f *ast.File) ast.Stmt { return first[*ast.DeclStmt](f) }, false},
		{"label", "package p\nfunc f() { L: g() }\n", func(f *ast.File) ast.Stmt { return first[*ast.LabeledStmt](f) }, false},
		{"block", "package p\nfunc f() { { g() } }\n", func(f *ast.File) ast.Stmt { return first[*ast.BlockStmt](f) }, false},
		{"for post", "package p\nfunc f() { for i = 0; i < 3; i++ { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.IncDecStmt](f) }, false},
		{"for init", "package p\nfunc f() { for i = 0; i < 3; i++ { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"if init", "package p\nfunc f() { if x = 0; x < 3 { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"switch init", "package p\nfunc f() { switch x = 0; x { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"type switch init", "package p\nfunc f(i any) { switch x = 0; v := i.(type) { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"select receive guard", "package p\nfunc f() { select { case x = <-ch: } }\n", func(f *ast.File) ast.Stmt { return first[*ast.AssignStmt](f) }, false},
		{"labeled loop", "package p\nfunc f() { L: for { } }\n", func(f *ast.File) ast.Stmt { return first[*ast.ForStmt](f) }, false},
		{"case clause body", "package p\nfunc f() { switch { case true: g() } }\n", func(f *ast.File) ast.Stmt { return first[*ast.ExprStmt](f) }, true},
		{"comm clause body", "package p\nfunc f() { select { default: g() } }\n", func(f *ast.File) ast.Stmt { return first[*ast.ExprStmt](f) }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.src)
			if got := switchableStmt(file, tc.pick(file)); got != tc.want {
				t.Errorf("switchableStmt = %v, want %v", got, tc.want)
			}
		})
	}
}

// boolExpr is the first cut's rule for switching an expression site as bool
// without types: the original is syntactically bool, its replacement is, or the
// language forces the site to bool. Any other expression falls back, to switch
// once go/types gives its result type. Each of the three is isolated: a case
// where it alone holds.
func TestBoolExpr(t *testing.T) {
	expr := func(s string) ast.Expr {
		e, err := parser.ParseExpr(s)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	for _, tc := range []struct {
		name string
		file string
		node func(*ast.File) ast.Expr
		repl ast.Expr
		want bool
	}{
		{"original is boolean", "package p\n", func(*ast.File) ast.Expr { return expr("a > b") }, expr("x"), true},
		{"replacement is boolean", "package p\n", func(*ast.File) ast.Expr { return expr("x") }, expr("a > b"), true},
		{"forced to boolean by context", "package p\nfunc f() { if x { } }\n", func(f *ast.File) ast.Expr { return first[*ast.IfStmt](f).Cond }, expr("y"), true},
		{"neither boolean nor forced", "package p\n", func(*ast.File) ast.Expr { return expr("x") }, expr("y"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.file)
			if got := boolExpr(file, tc.node(file), tc.repl); got != tc.want {
				t.Errorf("boolExpr = %v, want %v", got, tc.want)
			}
		})
	}
}

// reparsesStmt is true if text is a valid statement body. The planner switches
// a statement site only when the mutant text re-parses as a statement, so a
// mis-sliced range falls back to its own overlay instead of breaking the
// one-build package.
func TestReparsesStmt(t *testing.T) {
	for _, tc := range []struct {
		text string
		want bool
	}{
		{"s--", true},
		{"1 +", false},
	} {
		t.Run(tc.text, func(t *testing.T) {
			if got := reparsesStmt(tc.text); got != tc.want {
				t.Errorf("reparsesStmt(%q) = %v, want %v", tc.text, got, tc.want)
			}
		})
	}
}

// classify is the switch kind and closure type for an original node with its
// mutant text, or the reason it is not switchable. An expression switches as
// bool when it re-parses and the first cut can read it as bool; a plain
// statement switches when its text re-parses; everything else falls back.
func TestClassify(t *testing.T) {
	expr := func(s string) ast.Node {
		e, err := parser.ParseExpr(s)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	for _, tc := range []struct {
		name    string
		file    string
		node    func(*ast.File) ast.Node
		mutated string
		kind    string
		typ     string
		reason  string
	}{
		{"boolean expression", "package p\n", func(*ast.File) ast.Node { return expr("a > b") }, "a >= b", "expr", "bool", ""},
		{"replacement not an expression", "package p\n", func(*ast.File) ast.Node { return expr("a > b") }, "a +", "", "", "replacement is not an expression"},
		{"non-boolean expression", "package p\n", func(*ast.File) ast.Node { return expr("a + b") }, "a - b", "", "", "non-boolean expression"},
		{"constant context: const value", "package p\n\nconst c = 1 < 2\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f) }, "1 <= 2", "", "", "constant context"},
		{"constant context: array length", "package p\n\nvar a [3]int\n", func(f *ast.File) ast.Node { return first[*ast.BasicLit](f) }, "4", "", "", "constant context"},
		{"go call", "package p\n\nfunc f() { go g() }\nfunc g() {}\n", func(f *ast.File) ast.Node { return first[*ast.GoStmt](f).Call }, "h()", "", "", "go/defer call"},
		{"defer call", "package p\n\nfunc f() { defer g() }\nfunc g() {}\n", func(f *ast.File) ast.Node { return first[*ast.DeferStmt](f).Call }, "h()", "", "", "go/defer call"},
		{"sub-expression of a const value", "package p\n\nconst c = 1 + 2*3\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f).Y }, "2 / 3", "", "", "constant context"},
		{"switchable statement", "package p\nfunc f() { c := 0; c++ }\n", func(f *ast.File) ast.Node { return first[*ast.IncDecStmt](f) }, "_ = c", "stmt", "", ""},
		{"unswitchable statement", "package p\nfunc f() { x := 1; _ = x }\n", func(f *ast.File) ast.Node { return first[*ast.AssignStmt](f) }, "_ = 1", "", "", "unswitchable statement"},
		{"for post header slot", "package p\nfunc f() { for i = 0; i < 3; i++ { } }\n", func(f *ast.File) ast.Node { return first[*ast.IncDecStmt](f) }, "i--", "", "", "statement in a header slot"},
		{"for init header slot", "package p\nfunc f() { for i = 0; i < 3; i++ { } }\n", func(f *ast.File) ast.Node { return first[*ast.AssignStmt](f) }, "i = 1", "", "", "statement in a header slot"},
		{"if init header slot", "package p\nfunc f() { if x = 0; x < 3 { } }\n", func(f *ast.File) ast.Node { return first[*ast.AssignStmt](f) }, "x = 1", "", "", "statement in a header slot"},
		{"switch init header slot", "package p\nfunc f() { switch x = 0; x { } }\n", func(f *ast.File) ast.Node { return first[*ast.AssignStmt](f) }, "x = 1", "", "", "statement in a header slot"},
		{"replacement not a statement", "package p\nfunc f() { c := 0; c++ }\n", func(f *ast.File) ast.Node { return first[*ast.IncDecStmt](f) }, "1 +", "", "", "replacement is not a statement"},
		{"unsupported node", "package p\n", func(*ast.File) ast.Node { return &ast.Field{} }, "x", "", "", "unsupported node"},
		{"block", "package p\nfunc f() { g() }\n", func(f *ast.File) ast.Node { return first[*ast.BlockStmt](f) }, "g()", "block", "", ""},
		{"block replacement not a statement list", "package p\nfunc f() { g() }\n", func(f *ast.File) ast.Node { return first[*ast.BlockStmt](f) }, "1 +", "", "", "replacement is not a statement list"},
		{"clause", "package p\nfunc f() { switch { case true: g() } }\n", func(f *ast.File) ast.Node { return first[*ast.CaseClause](f) }, "g()", "clause", "", ""},
		{"clause replacement not a statement list", "package p\nfunc f() { switch { case true: g() } }\n", func(f *ast.File) ast.Node { return first[*ast.CaseClause](f) }, "1 +", "", "", "replacement is not a statement list"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.file)
			kind, typ, reason := classifyTyped(file, tc.node(file), tc.mutated, nil)
			if kind != tc.kind || typ != tc.typ || reason != tc.reason {
				t.Errorf("classify = %q, %q, %q; want %q, %q, %q", kind, typ, reason, tc.kind, tc.typ, tc.reason)
			}
		})
	}
}

// inConstantContext is true for an expression in a constant-only position: the
// value of a const declaration or an array length. A node outside any such
// position, and a slice's nil length, are not constant contexts.
func TestInConstantContext(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		node func(*ast.File) ast.Node
		want bool
	}{
		{"const value", "package p\n\nconst c = 1 + 2\n", func(f *ast.File) ast.Node { return first[*ast.BinaryExpr](f) }, true},
		{"array length", "package p\n\nvar a [3]int\n", func(f *ast.File) ast.Node { return first[*ast.BasicLit](f) }, true},
		{"a node outside the array", "package p\n\nvar a [3]int\nvar n = 5\n", func(f *ast.File) ast.Node { return last[*ast.BasicLit](f) }, false},
		{"a slice has no length", "package p\n\nvar s []int\nvar n = 5\n", func(f *ast.File) ast.Node { return first[*ast.BasicLit](f) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.src)
			if got := inConstantContext(file, tc.node(file)); got != tc.want {
				t.Errorf("inConstantContext = %v, want %v", got, tc.want)
			}
		})
	}
}

// contains is true when inner lies within outer by position, so a changed
// sub-expression of a constant value or array length is caught, not only the
// whole value.
func TestContains(t *testing.T) {
	outer, err := parser.ParseExpr("a + b")
	if err != nil {
		t.Fatal(err)
	}
	bin := outer.(*ast.BinaryExpr)
	for _, tc := range []struct {
		name         string
		outer, inner ast.Node
		want         bool
	}{
		{"same node", bin, bin, true},
		{"left operand shares the start", bin, bin.X, true},
		{"right operand shares the end", bin, bin.Y, true},
		{"left does not contain right", bin.X, bin.Y, false},
		{"right does not contain left", bin.Y, bin.X, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := contains(tc.outer, tc.inner); got != tc.want {
				t.Errorf("contains = %v, want %v", got, tc.want)
			}
		})
	}
}

// siteOf is the switch site for a mutant whose overlay is mut against the
// original file: the AST diff's deepest differing node pair gives the original
// node, whose byte range and overlay text siteOf returns, classified. A
// comparison change is an expression site; an expression statement an
// assignment replaces, and c++ turned into an assignment, are statement sites.
// A change the deepest pair does not classify, a non-boolean expression, or an
// overlay that does not parse is a fallback with its reason.
func TestSiteOf(t *testing.T) {
	for _, tc := range []struct {
		name      string
		orig, mut string
		n         int
		want      *site // nil for a fallback
		reason    string
	}{
		{
			"comparison",
			"package p\n\nfunc f(a, b int) bool { return a > b }\n",
			"package p\n\nfunc f(a, b int) bool { return a >= b }\n",
			7, &site{n: 7, kind: "expr", mutated: "a >= b", typ: "bool"}, "",
		},
		{
			"statement removal",
			"package p\n\nfunc f() { g() }\nfunc g() int { return 0 }\n",
			"package p\n\nfunc f() { _ = g() }\nfunc g() int { return 0 }\n",
			3, &site{n: 3, kind: "stmt", mutated: "_ = g()"}, "",
		},
		{
			"increment",
			"package p\n\nfunc f() { c := 0; c++ }\n",
			"package p\n\nfunc f() { c := 0; _ = c }\n",
			3, &site{n: 3, kind: "stmt", mutated: "_ = c"}, "",
		},
		{
			"unsupported node",
			"package p\n\nvar x = 1\n",
			"package p\n\nvar x = 1\nvar y = 2\n",
			1, nil, "unsupported node",
		},
		{
			"non-boolean",
			"package p\n\nfunc f(a, b int) int { return a + b }\n",
			"package p\n\nfunc f(a, b int) int { return a - b }\n",
			1, nil, "non-boolean expression",
		},
		{
			"overlay does not parse",
			"package p\n\nfunc f() { g() }\nfunc g() {}\n",
			"package p\n\nfunc f() { g( }\nfunc g() {}\n",
			1, nil, "overlay does not parse",
		},
		{
			"block rewrite",
			"package p\n\nfunc f() { a(); b() }\n",
			"package p\n\nfunc f() { a() }\n",
			3, &site{n: 3, kind: "block", mutated: " a() "}, "",
		},
		{
			"clause rewrite",
			"package p\n\nfunc f() { switch { case true: g(); h() } }\n",
			"package p\n\nfunc f() { switch { case true: g() } }\n",
			4, &site{n: 4, kind: "clause", mutated: " g()"}, "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, fset := parseFile(t, tc.orig)
			got, reason := siteOfTyped(tc.n, []byte(tc.orig), []byte(tc.mut), file, fset, nil)
			if reason != tc.reason {
				t.Errorf("reason = %q, want %q", reason, tc.reason)
			}
			if tc.want == nil {
				if got != nil {
					t.Errorf("site = %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatalf("site = nil, want %+v", tc.want)
			}
			if got.n != tc.want.n || got.kind != tc.want.kind || got.mutated != tc.want.mutated || got.typ != tc.want.typ {
				t.Errorf("site = %+v, want n=%d kind=%q mutated=%q typ=%q", got, tc.want.n, tc.want.kind, tc.want.mutated, tc.want.typ)
			}
		})
	}
}

// mutantVar is the source of the file the planner adds to a switched package:
// the toddMutant variable the rendered switches read, set once from the
// TODD_MUTANT the helper exports for the mutant it is running.
func TestMutantVar(t *testing.T) {
	got := mutantVar("calc")
	want := "package calc\n\nimport (\n\t\"os\"\n\t\"strconv\"\n)\n\nvar toddMutant, _ = strconv.Atoi(os.Getenv(\"TODD_MUTANT\"))\n"
	if got != want {
		t.Errorf("mutantVar =\n%q\nwant\n%q", got, want)
	}
}

// keep partitions sites into those the planner switches and those that fall
// back. Sites are taken in source order, the earliest (start, end) first.
// Sites at the same place share one switch and are all kept, and so are sites
// that hold others (#1251); a site that partly overlaps a kept site cannot
// nest, so it falls back. The input is left in its original order.
func TestKeep(t *testing.T) {
	s := func(n, start, end int) *site { return &site{n: n, start: start, end: end, kind: "expr"} }
	ns := func(ss []*site) []int {
		out := []int{}
		for _, x := range ss {
			out = append(out, x.n)
		}
		return out
	}
	for _, tc := range []struct {
		name       string
		sites      []*site
		kept, drop []int
	}{
		{"disjoint", []*site{s(1, 0, 3), s(2, 5, 8)}, []int{1, 2}, []int{}},
		{"same place grouped", []*site{s(1, 0, 3), s(2, 0, 3)}, []int{1, 2}, []int{}},
		{"adjacent touching", []*site{s(1, 0, 3), s(2, 3, 6)}, []int{1, 2}, []int{}},
		{"ends where a smaller keep starts", []*site{s(1, 0, 3), s(2, 3, 5)}, []int{1, 2}, []int{}},
		{"nested keeps both (#1251)", []*site{s(1, 0, 10), s(2, 2, 5)}, []int{1, 2}, []int{}},
		{"same start keeps both (#1251)", []*site{s(1, 0, 5), s(2, 0, 3)}, []int{2, 1}, []int{}},
		{"same end keeps both (#1251)", []*site{s(1, 0, 5), s(2, 3, 5)}, []int{1, 2}, []int{}},
		{"a nest and a disjoint one stay (#1251)", []*site{s(1, 0, 3), s(2, 1, 2), s(3, 5, 8)}, []int{1, 2, 3}, []int{}},
		{"overlaps an earlier keep, not the last", []*site{s(1, 0, 5), s(2, 20, 25), s(3, 3, 18)}, []int{1, 2}, []int{3}},
		{"sorted into source order", []*site{s(1, 5, 8), s(2, 0, 3)}, []int{2, 1}, []int{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := ns(tc.sites)
			kept, drop := keep(tc.sites)
			if !slices.Equal(ns(kept), tc.kept) || !slices.Equal(ns(drop), tc.drop) {
				t.Errorf("keep = kept %v drop %v; want kept %v drop %v", ns(kept), ns(drop), tc.kept, tc.drop)
			}
			if !slices.Equal(ns(tc.sites), before) {
				t.Errorf("keep reordered its input to %v, want %v", ns(tc.sites), before)
			}
		})
	}
}

// switchFile is the schemata source of one production file and the mutants of
// it that fell back: each mutant's overlay is a switch site where siteOf can
// place it and it does not overlap a kept site; the kept sites are rendered
// into the original, the rest fall back with their reason. A file that does not
// parse switches nothing, and every mutant of it falls back.
func TestSwitchFile(t *testing.T) {
	mo := func(n int, s string) mutantOverlay { return mutantOverlay{n: n, overlay: []byte(s)} }
	for _, tc := range []struct {
		name     string
		orig     string
		mutants  []mutantOverlay
		switched string
		fbs      []fallback
	}{
		{
			"switches a boolean expression",
			"package c\n\nfunc f(a, b int) bool { return a > b }\n",
			[]mutantOverlay{mo(1, "package c\n\nfunc f(a, b int) bool { return a >= b }\n")},
			"package c\n\nfunc f(a, b int) bool { return func() bool {\nswitch toddMutant {\ncase 1:\nreturn a >= b\n}\nreturn a > b\n}() }\n",
			nil,
		},
		{
			"falls back a non-boolean expression",
			"package c\n\nfunc f(a, b int) int { return a + b }\n",
			[]mutantOverlay{mo(1, "package c\n\nfunc f(a, b int) int { return a - b }\n")},
			"package c\n\nfunc f(a, b int) int { return a + b }\n",
			[]fallback{{1, "non-boolean expression"}},
		},
		{
			"switches a mutant after a fallback",
			"package c\n\nfunc f(a, b int) bool { return a + b > 0 }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b int) bool { return a - b > 0 }\n"),
				mo(2, "package c\n\nfunc f(a, b int) bool { return a + b >= 0 }\n"),
			},
			"package c\n\nfunc f(a, b int) bool { return func() bool {\nswitch toddMutant {\ncase 2:\nreturn a + b >= 0\n}\nreturn a + b > 0\n}() }\n",
			[]fallback{{1, "non-boolean expression"}},
		},
		{
			"switches a site around a switched one (#1251)",
			"package c\n\nfunc f(a, b, c, d int) bool { return a > b && c > d }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b, c, d int) bool { return a >= b && c > d }\n"),
				mo(2, "package c\n\nfunc f(a, b, c, d int) bool { return a > b || c > d }\n"),
			},
			"package c\n\nfunc f(a, b, c, d int) bool { return func() bool {\nswitch toddMutant {\ncase 2:\nreturn a > b || c > d\n}\nreturn func() bool {\nswitch toddMutant {\ncase 1:\nreturn a >= b\n}\nreturn a > b\n}() && c > d\n}() }\n",
			nil,
		},
		{
			"falls back every mutant of an unparseable file",
			"this is not go\n",
			[]mutantOverlay{mo(1, "x"), mo(2, "y")},
			"this is not go\n",
			[]fallback{{1, "file does not parse"}, {2, "file does not parse"}},
		},
		{
			"switches a block rewrite",
			"package c\n\nfunc f() { a(); b() }\n",
			[]mutantOverlay{mo(1, "package c\n\nfunc f() { a() }\n")},
			"package c\n\nfunc f() {\nif toddMutant == 1 {\n a() \n} else {\n a(); b() \n}\n}\n",
			nil,
		},
		{
			"an expression inside a block switches in the block's original (#1251)",
			"package c\n\nfunc f(a, b int) { c := a < b; g(c) }\n",
			[]mutantOverlay{
				mo(1, "package c\n\nfunc f(a, b int) { c := a < b }\n"),
				mo(2, "package c\n\nfunc f(a, b int) { c := a <= b; g(c) }\n"),
			},
			"package c\n\nfunc f(a, b int) {\nif toddMutant == 1 {\n c := a < b \n} else {\n c := func() bool {\nswitch toddMutant {\ncase 2:\nreturn a <= b\n}\nreturn a < b\n}(); g(c) \n}\n}\n",
			nil,
		},
		{
			"falls back a block that changed kind",
			"package c\n\nfunc f() { { a() } }\n",
			[]mutantOverlay{mo(1, "package c\n\nfunc f() { a() }\n")},
			"package c\n\nfunc f() { { a() } }\n",
			[]fallback{{1, "block or clause changed kind"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			switched, fbs := switchFileTyped([]byte(tc.orig), tc.mutants, nil)
			if switched != tc.switched {
				t.Errorf("switched =\n%q\nwant\n%q", switched, tc.switched)
			}
			if !slices.Equal(fbs, tc.fbs) {
				t.Errorf("fbs = %v, want %v", fbs, tc.fbs)
			}
		})
	}
}

// first is the first node of type T in f, in source order, for the AST tests.
func first[T ast.Node](f *ast.File) T {
	var found T
	ok := false
	ast.Inspect(f, func(n ast.Node) bool {
		if t, is := n.(T); is && !ok {
			found, ok = t, true
		}
		return true
	})
	return found
}

// last is the last node of type T in f, in source order, for the AST tests.
func last[T ast.Node](f *ast.File) T {
	var found T
	ast.Inspect(f, func(n ast.Node) bool {
		if t, is := n.(T); is {
			found = t
		}
		return true
	})
	return found
}
