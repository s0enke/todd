package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/toddignore"
)

// unitsRecorded is toy that counts its commands of every test and records
// the units of each of its units commands.
type unitsRecorded struct {
	toy.Toy
	all   *int
	units *[][]lang.Unit
}

func (r unitsRecorded) TestCommand(timeout time.Duration) []string {
	*r.all++
	return r.Toy.TestCommand(timeout)
}

func (r unitsRecorded) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*r.units = append(*r.units, units)
	return r.Toy.UnitsCommand(limit, units)
}

// Caught times the unmutated run of the units chosen for its mutants, each
// unit once though several mutants chose it; with no mutant nothing runs.
func TestCaughtUnmutatedRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	mutant := func(op string) lang.Mutant {
		return lang.Mutant{File: "calc.toy", Line: 2, Mutator: "arithmetic/base", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+\techo $(($1 " + op + " $2))\n"}
	}
	add := lang.Unit{Package: ".", Test: "test_add"}
	notAdd := func(u []lang.Unit) bool { return len(u) != 1 || u[0].Package != add.Package || u[0].Test != add.Test }
	for _, c := range []struct {
		name    string
		mutants []lang.Mutant
		runs    bool
	}{
		{"no mutant", nil, false},
		{"two mutants, one unit", []lang.Mutant{mutant("-"), mutant("*")}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var all int
			var units [][]lang.Unit
			cfg := runner.LoadConfig()
			cfg.TestTimeout = 60 * time.Second

			_, problem := Caught(toddignore.VCS, unitsRecorded{all: &all, units: &units}, cfg, nil, root, nil, c.mutants, func(lang.Mutant) []lang.Unit { return []lang.Unit{add} })

			if problem != "" || (len(units) > 0) != c.runs || !c.runs && all > 0 || slices.ContainsFunc(units, notAdd) {
				t.Errorf("units commands %v, commands of every test %d, problem %q; want test_add once each, any: %v", units, all, problem, c.runs)
			}
		})
	}
}
