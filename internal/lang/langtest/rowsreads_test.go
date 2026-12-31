package langtest

import (
	"reflect"
	"testing"
)

// Each row carries its step's reads fact (#2197).
func TestRowsReads(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: allow, cause: green, after: green, reads: {p: [q/q.toy], q: []}}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if want := map[string][]string{"p": {"q/q.toy"}, "q": {}}; rows[0].Reads != nil || !reflect.DeepEqual(rows[1].Reads, want) {
		t.Errorf("reads %v and %v, want none and %v", rows[0].Reads, rows[1].Reads, want)
	}
}
