package testedit

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A file whose ran lines include one outside every function makes the target
// of its package the whole package, whatever the package's other files give
// and in whichever order they come (#1825). Another package keeps its
// functions.
func TestRanTargetsInLineOutsideFunctionsIsTheWholePackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"add.toy":     "add() {\n\techo $(($1 + $2))\n}\n",
		"init.toy":    "ready=1\n",
		"sub.toy":     "sub() {\n\techo $(($1 - $2))\n}\n",
		"neg/neg.toy": "neg() {\n\techo $((-$1))\n}\n",
	})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_all", Ran: []lang.Block{
			{File: "add.toy", From: 2, To: 2},
			{File: "init.toy", From: 1, To: 1},
			{File: "sub.toy", From: 2, To: 2},
			{File: "neg/neg.toy", From: 2, To: 2},
		}},
	}}
	want := map[string]cycle.Target{".": {Whole: true}, "neg": {Funcs: []string{"neg"}}}

	for range 20 { // map order is random
		targets, _ := RanTargetsIn(toy.Toy{}, root, cov, ".", []string{"test_all"}, nil)

		if !reflect.DeepEqual(targets, want) {
			t.Fatalf("got %+v, want %+v", targets, want)
		}
	}
}
