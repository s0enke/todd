package langtest

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// diffToy is toy with a diff mode: its run writes report, a toy mutation
// report, only if `git diff HEAD` sees file alone; otherwise it fails.
type diffToy struct {
	toy.Toy
	file, report string
}

func (d diffToy) DiffMutation(string) ([]string, string) {
	return []string{"sh", "-c", `[ "$(git diff --name-only HEAD)" = "$1" ] && printf '%s' "$2" > mutants.txt`, "sh", d.file, d.report}, "mutants.txt"
}

func (d diffToy) TestsDiffMutation(dir string, _ []string, _ time.Duration) ([]string, string) {
	return d.DiffMutation(dir)
}

// noReport is a diff mode whose run writes no report.
type noReport struct{ diffToy }

func (noReport) DiffMutation(string) ([]string, string) { return []string{"true"}, "mutants.txt" }

// A row's mutants fact holds in the tree after its step, a denied one's
// too (#922): the adapter's diff mode mutates the lines the step changed,
// and each survivor meets the whole project, detected as pass 2 tells
// (mutation.Detected). survived: at least one survives; detected: each is
// detected; no mutant fails both. A failure names the row, the value and
// each mutant with its line. A row without the field runs no mutation.
func TestCheckMutants(t *testing.T) {
	sub := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	calcStep := corpus.Change{File: "calc.toy", Old: "$1 - $2", New: "$2 - $1"}
	mulStep := corpus.Change{File: "mul.toy", Write: "mul() {\n\techo $(($1 * $2))\n}\n"}
	survived5 := "survived calc.toy 5 \techo $(($2 - $1))\n" // sub: no test runs it
	survived2 := "survived calc.toy 2 \techo $(($1 + $2))\n" // add: test_add detects it
	killed2 := "killed calc.toy 2 \techo $(($1 + $2))\n"
	calc := func(report string) diffToy { return diffToy{file: "calc.toy", report: report} }
	for _, tc := range []struct {
		name    string
		l       lang.Language
		mutants corpus.Mutants
		step    corpus.Change // zero: calcStep
		denied  bool
		err     string // in the error; "" none
	}{
		{"survived: one survives", calc(survived5 + killed2), "survived", corpus.Change{}, false, ""},
		{"survived: a denied step's", calc(survived5), "survived", corpus.Change{}, true, ""},
		{"survived: a new file", diffToy{file: "mul.toy", report: "survived mul.toy 2 \techo $(($1 * $2))\n"}, "survived", mulStep, false, ""},
		{"survived: each survivor alone", calc(survived2 + survived5), "survived", corpus.Change{}, false, ""},
		{"survived: the survivor meets all tests", calc(survived2), "survived", corpus.Change{}, false, "calc.toy:2 detected"},
		{"survived: all detected", calc(killed2), "survived", corpus.Change{}, false, "calc.toy:2 detected"},
		{"survived: no mutant", calc(""), "survived", corpus.Change{}, false, "no mutant"},
		{"detected: all detected", calc(killed2 + survived2), "detected", corpus.Change{}, false, ""},
		{"detected: one survives", calc(survived5 + killed2), "detected", corpus.Change{}, false, "calc.toy:5 survived"},
		{"detected: no mutant", calc(""), "detected", corpus.Change{}, false, "no mutant"},
		{"the run fails", diffToy{file: "other.toy"}, "survived", corpus.Change{}, false, "the mutation run failed"},
		{"no report", noReport{}, "survived", corpus.Change{}, false, "the report"},
		{"a survivor that does not apply", calc("survived calc.toy 5 \tnot this line\n"), "survived", corpus.Change{}, false, "calc.toy:5: line 5 does not match"},
		{"a step that can't apply", calc(""), "survived", corpus.Change{File: "calc.toy"}, true, "no old, append or write"},
		{"no diff mode", toy.Toy{}, "survived", corpus.Change{}, false, "no diff mode"},
		{"no field", toy.Toy{}, "", corpus.Change{}, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_EXEC", "")
			step := tc.step
			if step.File == "" {
				step = calcStep
			}
			r := Row{Name: "s/step1", Want: "green", Files: map[string]string{"calc.toy": sub, "calc_test.toy": calcTest}, Step: step, Mutants: tc.mutants}
			if !tc.denied {
				r.Changes = []corpus.Change{step}
			}

			err := r.Check(tc.l, t.TempDir(), nil)

			if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), "s/step1: mutants "+string(tc.mutants)) || !strings.Contains(err.Error(), tc.err)) {
				t.Errorf("got %v, want an error with %q", err, tc.err)
			}
		})
	}
}

// Each row carries its step's mutants, its step's change and the allowed
// changes before it, a denied step's too.
func TestRowsMutants(t *testing.T) {
	module(t, map[string]string{
		"testdata/corpus/catalogue/g/s.yaml":    "g/s:\n  steps:\n    - {kind: edit, expect: allow, cause: red, after: red}\n    - {kind: edit, expect: deny, cause: untested-change, after: red, mutants: survived}\n",
		"testdata/corpus/toy/base/calc.yaml":    "files:\n  calc.toy: x\n",
		"testdata/corpus/toy/fixtures/g/s.yaml": "base: calc\nsteps:\n  - {file: calc.toy, old: x, new: y}\n  - {file: calc.toy, old: y, new: z}\n",
	})
	one, two := corpus.Change{File: "calc.toy", Old: "x", New: "y"}, corpus.Change{File: "calc.toy", Old: "y", New: "z"}

	rows, err := Rows("toy", []string{"g/s"})

	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	if rows[0].Mutants != "" || rows[0].Step != one || len(rows[0].Before) != 0 {
		t.Errorf("step1: %+v", rows[0])
	}
	if rows[1].Mutants != "survived" || rows[1].Step != two || !reflect.DeepEqual(rows[1].Before, []corpus.Change{one}) {
		t.Errorf("step2: %+v", rows[1])
	}
}
