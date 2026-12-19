package testedit

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// RanTargetsIn reads a production file the tests ran from the tree with
// edited set (#1579): the map's lines are of that tree, so its functions
// and source are too.
func TestRanTargetsInReadsTheEditedTree(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_sub() {\n\t[ \"$(sub 3 2)\" = 1 ]\n}\n",
	})
	edited := "add() {\n\tx=$(($2 + $1))\n\techo $x\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 6, To: 6}}},
	}}

	targets, sources := RanTargetsIn(toy.Toy{}, root, cov, ".", []string{"test_sub"}, map[string]string{"calc.toy": edited})

	if sources["calc.toy"] != edited || len(targets["."].Funcs) != 1 || targets["."].Funcs[0] != "sub" {
		t.Errorf("got targets %+v and source %q, want sub of the edited calc.toy", targets, sources["calc.toy"])
	}
}
