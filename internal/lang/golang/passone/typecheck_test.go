package main

import (
	"go/ast"
	"testing"
)

// mutantAt maps a node to the switch branch that holds it (#1119): the planner
// renders each mutant as `if toddMutant == N { … }` or a `case N:` of a
// `switch toddMutant`, so a type error inside a branch names that mutant. A node
// in the original (an else, an ordinary if or switch, or after the switch) names
// no mutant, so an error there is the whole-package fallback's.
func TestMutantAt(t *testing.T) {
	stmt := "package p\nfunc f(s int) int {\n\tif toddMutant == 7 {\n\t\treturn s - 1\n\t} else {\n\t\treturn s + 1\n\t}\n}\n"
	expr := "package p\n\nvar a, b int\nvar _ = func() bool {\n\tswitch toddMutant {\n\tcase 3:\n\t\treturn a <= b\n\t}\n\treturn a > b\n}()\n"
	ret := func(f *ast.File) ast.Node { return first[*ast.ReturnStmt](f).Results[0] }
	lastRet := func(f *ast.File) ast.Node { return last[*ast.ReturnStmt](f).Results[0] }
	for _, tc := range []struct {
		name string
		src  string
		pick func(*ast.File) ast.Node
		n    int
		ok   bool
	}{
		{"statement branch", stmt, ret, 7, true},
		{"statement else is the original", stmt, lastRet, 0, false},
		{"expression case", expr, ret, 3, true},
		{"expression default is the original", expr, lastRet, 0, false},
		{"plain if is not a switch", "package p\nfunc g(a, b int) int {\n\tif a > b {\n\t\treturn 1\n\t}\n\treturn 2\n}\n", ret, 0, false},
		{"if on a call is not a switch", "package p\nfunc g() int {\n\tif h() {\n\t\treturn 1\n\t}\n\treturn 2\n}\n", ret, 0, false},
		{"equality on another name is not a switch", "package p\nfunc g(x int) int {\n\tif x == 7 {\n\t\treturn 1\n\t}\n\treturn 2\n}\n", ret, 0, false},
		{"equality on a call is not a switch", "package p\nfunc g() int {\n\tif h() == 7 {\n\t\treturn 1\n\t}\n\treturn 2\n}\n", ret, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, _ := parseFile(t, tc.src)
			n, ok := mutantAt(file, tc.pick(file))
			if n != tc.n || ok != tc.ok {
				t.Errorf("mutantAt = %d, %v; want %d, %v", n, ok, tc.n, tc.ok)
			}
		})
	}
}
