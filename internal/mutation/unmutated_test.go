package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// unitsRecorded is Go that counts its commands of every test and records
// the units of each of its units commands.
type unitsRecorded struct {
	golang.Go
	all   *int
	units *[][]lang.Unit
}

func (r unitsRecorded) TestCommand(timeout time.Duration) []string {
	*r.all++
	return r.Go.TestCommand(timeout)
}

func (r unitsRecorded) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*r.units = append(*r.units, units)
	return r.Go.UnitsCommand(limit, units)
}

// Caught times the unmutated run of the units chosen for its mutants, each
// unit once though several mutants chose it; with no mutant nothing runs.
func TestCaughtUnmutatedRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	mutant := func(op string) lang.Mutant {
		return lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a " + op + " b\n"}
	}
	add := lang.Unit{Package: "example.com/calc", Test: "TestAdd"}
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

			_, problem := Caught(unitsRecorded{all: &all, units: &units}, cfg, root, nil, c.mutants, func(lang.Mutant) []lang.Unit { return []lang.Unit{add} })

			if problem != "" || (len(units) > 0) != c.runs || !c.runs && all > 0 || slices.ContainsFunc(units, notAdd) {
				t.Errorf("units commands %v, commands of every test %d, problem %q; want TestAdd once each, any: %v", units, all, problem, c.runs)
			}
		})
	}
}
