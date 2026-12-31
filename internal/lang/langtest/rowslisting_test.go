package langtest

import (
	"reflect"
	"testing"
)

// Each row carries its step's reach and built facts (#1409).
func TestRowsListing(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: allow, cause: green, after: green, reach: {.: [., geo]}, built: false}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if rows[0].Reach != nil || rows[0].Built != nil {
		t.Errorf("step1: %+v", rows[0])
	}
	if !reflect.DeepEqual(rows[1].Reach, map[string][]string{".": {".", "geo"}}) || rows[1].Built == nil || *rows[1].Built {
		t.Errorf("step2: %+v", rows[1])
	}
}
