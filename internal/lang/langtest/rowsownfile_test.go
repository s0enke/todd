package langtest

import "testing"

// Rows opens the catalogue files of its ids only, so a test of one scenario
// depends on no other scenario's file (#2099): a broken neighbour does not
// matter.
func TestRowsOpensNoOtherScenario(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":      "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n",
		"testdata/corpus/catalogue/g/broken.yaml": "g/broken:\n  intnet: a typo\n",
		"testdata/corpus/toy/base/calc.yaml":      "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml":   "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 1 || rows[0].Name != "g/s/step1" {
		t.Errorf("rows %+v, %v; want g/s/step1", rows, err)
	}
}
