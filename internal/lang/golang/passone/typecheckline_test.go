package main

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A //line directive, as goyacc writes it, gives the code after it the name of
// another file. The type check (#2130) still finds the file of the error, and
// takes out the mutant that does not compile.
func TestTypeCheckOwnLineDirective(t *testing.T) {
	calc := strings.Replace(ownCalc, "func F", "//line parser.y:10\nfunc F", 1)
	root, plan, _ := ownTree(t, "calc/calc.go",
		strings.Replace(calc, "c++", "nope()", 1),
		strings.Replace(calc, "c++", "c--", 1),
	)
	fixture.WriteFile(t, root+"/calc/calc.go", calc)

	removed, problem := typeCheckOwn(root, "calc", plan)

	if got := slices.Collect(maps.Keys(removed)); problem != "" || !slices.Equal(got, []int{1}) {
		t.Errorf("removed %v, problem %q; want mutant 1 and no problem", got, problem)
	}
}
