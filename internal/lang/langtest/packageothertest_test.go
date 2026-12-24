package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A result of another package's test does not count against the package fact,
// also if the step's file, which no build compiles, has a test of that name
// (#1917): the root's test_add is no result of geo's.
func TestCheckPackageLeavesOutAnotherPackagesTest(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	step := corpus.Change{File: "geo/e2e_test.toy", Write: "#toy:build ignore\ntest_add() {\n\tfalse\n}\n"}
	files := map[string]string{"calc.toy": calc, "calc_test.toy": calcTest, "geo/geo.toy": "area() {\n\t:\n}\n", "geo/geo_test.toy": "test_area() {\n\t:\n}\n"}
	r := Row{Name: "s/step1", Want: "green", Files: files, Changes: []corpus.Change{step}, Step: step, Package: "geo"}

	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
