package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A change that removes its file leaves the tree without it (#1684): the
// failing test file is gone, and the change after it is made too.
func TestCheckRemove(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	failing := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"
	row := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": calc, "calc_test.toy": failing}, Changes: []corpus.Change{{File: "calc_test.toy", Remove: true}, {File: "b_test.toy", Write: calcTest}}}

	if err := row.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Error(err)
	}
}
