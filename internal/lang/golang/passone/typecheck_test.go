package main

import (
	"go/ast"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// checkSwitched type-checks the switched package and returns the file and node
// at the first type error, or ok=false when it type-checks (#1119). Over a
// committed fixture, a switched source whose branch holds an undefined name is
// not clean, and the error maps to that branch's mutant; a switched source
// whose branches all type-check is clean. The toddMutant variable is declared
// as a bare int, which is all the branches need; its run-time initializer and
// its os/strconv imports are the build's, not the check's.
func TestCheckSwitched(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":         "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":   "package calc\n\nfunc F(s int) int {\n\treturn s + base()\n}\n",
		"calc/helper.go": "package calc\n\nfunc base() int {\n\treturn 1\n}\n",
	})
	pl, err := listPkg(root, "calc")
	if err != nil {
		t.Fatal(err)
	}
	// helper.go is not in sources, so checkSwitched reads it from disk, as it
	// does for a package's files that no mutant switches.
	toddVar := "package calc\n\nvar toddMutant int\n"

	broken := "package calc\n\nfunc F(s int) int {\n\tif toddMutant == 1 {\n\t\treturn missing\n\t}\n\treturn s\n}\n"
	file, node, bad := checkSwitched(pl, map[string]string{"calc.go": broken, "toddmutant.go": toddVar})
	if !bad {
		t.Fatal("checkSwitched should report the undefined name in branch 1")
	}
	if n, ok := mutantAt(file, node); !ok || n != 1 {
		t.Errorf("the first error maps to mutant %d (ok %v); want 1", n, ok)
	}

	clean := "package calc\n\nfunc F(s int) int {\n\tif toddMutant == 1 {\n\t\treturn s - 1\n\t}\n\treturn s\n}\n"
	if _, _, bad := checkSwitched(pl, map[string]string{"calc.go": clean, "toddmutant.go": toddVar}); bad {
		t.Error("a clean switched source should type-check")
	}
}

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
