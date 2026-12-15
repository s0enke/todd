package main

import (
	"go/ast"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeCheckPrune switches a package's mutants, type-checks it, and takes out
// each mutant whose branch holds the first error, re-switching and re-checking
// until it is clean or an error falls outside every branch (#1119). A broken
// branch loses exactly its mutant and leaves a clean one; two broken branches
// need two rounds. An error outside every branch is a missing return: the
// mutant that still breaks the package alone loses its mutant, a clean sibling
// stays, and a baseline go/types itself rejects falls the package back whole.
func TestTypeCheckPrune(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\td := 0\n\td--\n\treturn c + d\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go": orig,
	})
	pl, err := listPkg(root, "calc")
	if err != nil {
		t.Fatal(err)
	}
	originals := map[string][]byte{"calc.go": []byte(orig)}
	overlay := func(n int, was, now string) mutantOverlay {
		return mutantOverlay{n, []byte(strings.Replace(orig, was, now, 1))}
	}

	t.Run("a broken branch loses its mutant, a clean one stays", func(t *testing.T) {
		byFile := map[string][]mutantOverlay{"calc.go": {
			overlay(1, "c++", "nope()"),
			overlay(2, "d--", "d++"),
		}}
		removed, whole := typeCheckPruneTyped(pl, "calc", originals, byFile, nil)
		if whole || !slices.Equal(removed, []int{1}) {
			t.Errorf("removed %v, whole %v; want [1], false", removed, whole)
		}
	})
	t.Run("two broken branches need two rounds", func(t *testing.T) {
		byFile := map[string][]mutantOverlay{"calc.go": {
			overlay(1, "c++", "nope1()"),
			overlay(2, "d--", "nope2()"),
		}}
		removed, whole := typeCheckPruneTyped(pl, "calc", originals, byFile, nil)
		slices.Sort(removed)
		if whole || !slices.Equal(removed, []int{1, 2}) {
			t.Errorf("removed %v, whole %v; want [1 2], false", removed, whole)
		}
	})
	t.Run("a dropped return breaks alone and loses its mutant", func(t *testing.T) {
		byFile := map[string][]mutantOverlay{"calc.go": {
			overlay(1, "return c + d", "_ = c"),
		}}
		removed, whole := typeCheckPruneTyped(pl, "calc", originals, byFile, nil)
		if whole || !slices.Equal(removed, []int{1}) {
			t.Errorf("removed %v, whole %v; want [1], false", removed, whole)
		}
	})
	t.Run("a dropped return loses its mutant, a clean sibling stays", func(t *testing.T) {
		byFile := map[string][]mutantOverlay{"calc.go": {
			overlay(1, "return c + d", "_ = c"),
			overlay(2, "d--", "d++"),
		}}
		removed, whole := typeCheckPruneTyped(pl, "calc", originals, byFile, nil)
		if whole || !slices.Equal(removed, []int{1}) {
			t.Errorf("removed %v, whole %v; want [1], false", removed, whole)
		}
	})
	t.Run("a baseline go/types rejects falls back whole", func(t *testing.T) {
		// A missing return is judged by fail-alone, which needs a baseline that
		// type-checks. Here go/types rejects the unswitched package (the real
		// case is cgo: gc compiles, go/types cannot), so every mutant would look
		// broken alone; the package goes whole rather than kill them all. pl is
		// built directly, since go list would not export a package gc rejects.
		src := "package calc\n\nvar bad = undefined\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
		pl := &pkgList{importPath: "calc", dir: t.TempDir(), goFiles: []string{"calc.go"}, exports: map[string]string{}}
		originals := map[string][]byte{"calc.go": []byte(src)}
		byFile := map[string][]mutantOverlay{"calc.go": {
			{1, []byte(strings.Replace(src, "return c", "_ = c", 1))},
		}}
		removed, whole := typeCheckPruneTyped(pl, "calc", originals, byFile, nil)
		if !whole || len(removed) != 0 {
			t.Errorf("removed %v, whole %v; want [], true", removed, whole)
		}
	})
}

// typeCheck reads the plan's overlays, lists the package and prunes
// the mutants whose switched branch does not compile (#1119): over a committed
// fixture with one broken overlay (a statement swapped for a call to an
// undefined name) and one clean one, it returns just the broken mutant.
func TestTypeCheckRemovesTheBroken(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	broken := "package calc\n\nfunc F() int {\n\tc := 0\n\tnope()\n\treturn c\n}\n"
	clean := "package calc\n\nfunc F() int {\n\tc := 0\n\tc--\n\treturn c\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   broken,
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   clean,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed := func() map[int]bool {
		removed, _ := typeCheck(root, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}})
		return removed
	}()

	if !removed[1] || removed[2] {
		t.Errorf("removed = %v; want the broken mutant 1 only", removed)
	}

	if r := func() map[int]bool {
		removed, _ := typeCheck(root, "missing", []mutant{{N: 1, ID: "a"}})
		return removed
	}(); len(r) != 0 {
		t.Errorf("a package that will not list removed %v; want none", r)
	}
}

// typeCheck removes a mutant that compiles only in the switched build (#1188):
// removing `!ran` leaves ran declared and not used, which the switched source
// hides, as its original branch still reads ran. The mutant's own source does
// not compile, so it is removed; a clean sibling stays.
func TestTypeCheckRemovesWhatBreaksAlone(t *testing.T) {
	orig := "package calc\n\nfunc F(limit int) bool {\n\tran := limit > 1\n\tif !ran || limit == 0 {\n\t\treturn true\n\t}\n\treturn false\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   strings.Replace(orig, "!ran || ", "false || ", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(orig, "limit > 1", "limit >= 1", 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}})

	if problem != "" || !removed[1] || removed[2] {
		t.Errorf("removed = %v, problem %q; want mutant 1 only, which does not compile alone", removed, problem)
	}
}

// brokenOwn blames no mutant when go/types rejects the unswitched package
// (#1188), as brokenAlone does (#1119): every mutant would look broken there
// (the real case is cgo). pl is built directly, since go list would not export
// a package gc rejects.
func TestBrokenOwnBaseline(t *testing.T) {
	src := "package calc\n\nvar bad = undefined\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "calc.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	pl := &pkgList{importPath: "calc", dir: dir, goFiles: []string{"calc.go"}, exports: map[string]string{}}

	broken := brokenOwn(pl, map[int]map[string]string{1: {"calc.go": strings.Replace(src, "c++", "c--", 1)}})

	if len(broken) != 0 {
		t.Errorf("broken %v; want none over a baseline go/types rejects", broken)
	}
}

// typeCheck surfaces a problem when the check cannot run (#1119): a package that
// will not list removes none and returns a non-empty problem naming it, so run
// logs the error rather than removing none in silence.
func TestTypeCheckProblem(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go": "package calc\n\nfunc F() int {\n\treturn 0\n}\n",
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "missing", []mutant{{N: 1, ID: "a"}})

	if len(removed) != 0 {
		t.Errorf("a package that will not list removed %v; want none", removed)
	}
	if !strings.Contains(problem, "missing") {
		t.Errorf("problem = %q; want a non-empty problem naming the package that would not list", problem)
	}
}

// realRunner wires typeCheck to todd's type check (#1119), so the real helper
// takes a mutant whose switched branch does not compile out of the switch and
// detects it without a build. Over a committed fixture with one broken overlay
// (a statement swapped for a call to an undefined name, an in-branch error) and
// one clean one, the wired function returns just the broken mutant; before it is
// wired the field is nil.
func TestRealRunnerTypeCheckRemoved(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	broken := "package calc\n\nfunc F() int {\n\tc := 0\n\tnope()\n\treturn c\n}\n"
	clean := "package calc\n\nfunc F() int {\n\tc := 0\n\tc--\n\treturn c\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   broken,
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   clean,
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	tc := realRunner(root).typeCheck
	if tc == nil {
		t.Fatal("realRunner did not wire typeCheck; want it set to todd's type check")
	}
	if removed, _ := tc([]mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, "calc"); !removed[1] || removed[2] {
		t.Errorf("removed = %v; want the broken mutant 1 only", removed)
	}
}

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
