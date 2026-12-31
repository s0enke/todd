package langtest

import "testing"

// An outside step builds no row, since no check judged it, and its change
// is on the next row's tree (#1425).
func TestRowsOutside(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: outside, does: a Bash write}\n    - {kind: edit, expect: allow, cause: red, after: green}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %+v, %v; want one", rows, err)
	}
	if r := rows[0]; r.Name != "g/s/step2" || len(r.Before) != 1 || r.Before[0].New != "y" || len(r.Changes) != 2 {
		t.Errorf("row %+v; want g/s/step2 on the outside change", r)
	}
}
