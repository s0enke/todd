package langtest

import (
	"testing"

	"github.com/s0enke/todd/internal/lang/toy"
)

// A bash step's row applies each of its changes, its file and each More,
// as the one Bash call leaves the tree (#1545): here the second file's
// change alone makes the step red.
func TestRowsOfABashStepApplyEachOfItsFiles(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: bash, expect: allow, cause: red, after: red}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: |\n    add() {\n    \techo $(($1 + $2))\n    }\n  calc_test.toy: |\n    . ./calc.toy\n    test_add() {\n    \t[ \"$(add 2 3)\" = 5 ]\n    }\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, append: \"# a note\\n\", more: {file: calc_test.toy, old: \"= 5\", new: \"= 6\"}}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %+v, %v; want g/s/step1", rows, err)
	}
	if err := rows[0].Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Errorf("%s: %v", rows[0].Name, err)
	}
}
