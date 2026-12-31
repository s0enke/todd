package langtest

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
)

// Each row carries its step's calls fact (#2069).
func TestRowsCalls(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: allow, cause: green, after: green, calls: {p: {test_add: [add]}}}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if want := (corpus.Calls{"p": {"test_add": {"add"}}}); rows[0].Calls != nil || !reflect.DeepEqual(rows[1].Calls, want) {
		t.Errorf("calls %v and %v, want none and %v", rows[0].Calls, rows[1].Calls, want)
	}
}
