package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A choice's CPU limit is Q84's rule on the map CPU times of the units its
// wall limit comes from (#1439); none when the wall limit is the timeout.
func TestSelectionForCPULimit(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	test := ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\ntest_sub() {\n\tsub 3 1\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod, "calc_test.toy": test})
	add := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	sub := []lang.Block{{File: "calc.toy", From: 4, To: 6}}
	timed := []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, CPU: time.Second, Ran: add},
		{Package: ".", Test: "test_sub", Elapsed: 3 * time.Second, CPU: 3 * time.Second, Ran: sub},
	}
	untimed := []lang.Unit{
		{Package: ".", Test: "test_add", CPU: time.Second, Ran: add},
		{Package: ".", Test: "test_sub", Elapsed: 3 * time.Second, CPU: 3 * time.Second, Ran: sub},
	}
	for _, row := range []struct {
		name  string
		units []lang.Unit
		facts SelectionFacts
		funcs []string
		want  time.Duration
	}{
		{"the chosen tests'", timed, SelectionFacts{}, []string{"add"}, runner.Limit(time.Second)},
		{"the package's for an untimed test", timed, SelectionFacts{File: "calc_test.toy", Content: test + "test_new() {\n\tadd 1 1\n}\n"}, []string{"add"}, runner.Limit(4 * time.Second)},
		{"none for a chosen unit without a time", untimed, SelectionFacts{}, []string{"add"}, 0},
		{"the passing units' of a whole package", timed, SelectionFacts{Passing: []lang.UnitID{{".", "test_sub"}}}, nil, runner.Limit(3 * time.Second)},
		{"the package's for an untimed passing test", timed, SelectionFacts{Passing: []lang.UnitID{{".", "test_sub"}, {".", "test_new"}}}, nil, runner.Limit(4 * time.Second)},
		{"none for a passing unit without a time", untimed, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}}, nil, 0},
	} {
		t.Run(row.name, func(t *testing.T) {
			cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: row.units}
			var files map[string]string // none in a row without an edit
			if row.facts.File != "" {
				files = map[string]string{row.facts.File: row.facts.Content}
			}
			s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{TestTimeout: time.Hour}, root, files, row.facts)

			if got := s.For(".", row.funcs).CPULimit; got != row.want {
				t.Errorf("CPU limit %s, want %s", got, row.want)
			}
		})
	}
}
