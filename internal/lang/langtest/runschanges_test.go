package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// The tree of the runs fact has the changes before the step and all changes of
// a bash step: a test can run the step's file only through a file of each
// (#2201).
func TestCheckRunsNeedsEachChange(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	link := corpus.Change{File: "lib/link.toy", Write: "#toy:build ignore\n. ./geo/geo.toy\n"}
	step := corpus.Change{File: "geo/geo.toy", Write: "#toy:build ignore\narea() {\n\techo 6\n}\n"}
	step.More = &corpus.Change{File: "e2e/geo_test.toy", Write: ". ./lib/link.toy\ntest_area() {\n\t[ \"$(area)\" = 6 ]\n}\n"}
	files := map[string]string{"calc.toy": "add() {\n\techo 5\n}\n", "calc_test.toy": calcTest}
	r := Row{Name: "s/step2", Files: files, Before: []corpus.Change{link}, Step: step, Runs: "e2e"}

	if err := r.checkRuns(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
