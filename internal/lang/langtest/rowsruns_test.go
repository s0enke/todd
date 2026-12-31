package langtest

import "testing"

// Each row carries its step's runs fact (#2201).
func TestRowsRuns(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: allow, cause: green, after: green, runs: geo}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if rows[0].Runs != "" || rows[1].Runs != "geo" {
		t.Errorf("runs %q and %q, want none and geo", rows[0].Runs, rows[1].Runs)
	}
}
