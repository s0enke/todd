package langtest

import "testing"

// Each row carries its step's beside fact (#1957).
func TestRowsBeside(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: allow, cause: green, after: green, beside: nothing}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if rows[0].Beside != "" || rows[1].Beside != "nothing" {
		t.Errorf("beside %q, %q; want \"\", nothing", rows[0].Beside, rows[1].Beside)
	}
}
