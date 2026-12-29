package mutation

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// mergedPlan is passOnePlan of m with the planned map of a selection of
// units, two data sets of test_add, and passing, where line 2 stands for
// line 10 (roborev 2983).
func mergedPlan(t *testing.T, m lang.Mutant, units []lang.Unit, passing []lang.UnitID) []lang.PassOneMutant {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	k := standsFor{log: filepath.Join(t.TempDir(), "asked.log"), answer: map[lang.Line]lang.Stand{
		{File: "calc.toy", Line: 2}: {Lines: []lang.Line{{File: "calc.toy", Line: 10}}},
	}}
	cov := lang.CoverageMap{Units: units, Packages: map[string]string{".": "."}}
	c := runner.LoadConfig()
	s := BoundSelection(testruntest.MapOf(cov), k, c, root, nil, SelectionFacts{Passing: passing})
	run, _, problem := passOnePlan(git.Adapter{}, k, c, root, map[string]string{}, ".", []lang.Mutant{m}, s.plannedMap())
	if problem != "" {
		t.Fatalf("problem %q", problem)
	}
	return run
}

// mergedUnit is data set test of test_add, run for took, that ran line.
func mergedUnit(test string, line int, took time.Duration) lang.Unit {
	return lang.Unit{Package: ".", Test: test, Ran: []lang.Block{{File: "calc.toy", From: line, To: line}}, Elapsed: took, CPU: took}
}

// A mutant planned by its top-level test's name, through a line standing
// for it, is planned at the limit of all that test's data sets (roborev
// 2983): the name runs them all, so the limit of one of them would stop
// the run early and count the mutant as detected. The planned map leaves
// the selection's map as it was.
func TestPassOnePlanMergedDataSets(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	units := []lang.Unit{mergedUnit("test_add/x", 9, time.Second), mergedUnit("test_add/y", 10, 30*time.Second)}
	keep := []lang.Unit{mergedUnit("test_add/x", 9, time.Second), mergedUnit("test_add/y", 10, 30*time.Second)}

	run := mergedPlan(t, m, units, nil)

	want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}, Limit: runner.Limit(31 * time.Second), CPULimit: runner.Limit(31 * time.Second)}}
	if !reflect.DeepEqual(run, want) || !reflect.DeepEqual(units, keep) {
		t.Errorf("run %+v, map units %+v; want %+v, %+v", run, units, want, keep)
	}
}

// A mutant that one data set covers directly, with its top-level test
// passing, is planned by that test's name at the limit of all its data
// sets: the name runs them all (roborev 2983).
func TestPassOnePlanMergedDirect(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 9, Mutator: "statement/remove"}

	run := mergedPlan(t, m, []lang.Unit{mergedUnit("test_add/x", 9, time.Second), mergedUnit("test_add/y", 10, 30*time.Second)}, []lang.UnitID{{".", "test_add"}})

	want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}, Limit: runner.Limit(31 * time.Second), CPULimit: runner.Limit(31 * time.Second)}}
	if !reflect.DeepEqual(run, want) {
		t.Errorf("run %+v; want %+v", run, want)
	}
}

// A unit planned by its top-level test's name carries the times of that
// test's data sets planned by their own names too, as that name runs them
// (roborev 2986); a data set of the same name in another package is
// another test.
func TestPassOnePlanMergedOwnNamed(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	for _, pkg := range []string{".", "other"} {
		y := mergedUnit("test_add/y", 9, 30*time.Second)
		y.Package = pkg
		limit := runner.Limit(31 * time.Second)
		if pkg != "." {
			limit = runner.Limit(time.Second)
		}

		run := mergedPlan(t, m, []lang.Unit{mergedUnit("test_add/x", 10, time.Second), y}, []lang.UnitID{{".", "test_add"}, {pkg, "test_add/y"}})

		want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}, Limit: limit, CPULimit: limit}}
		if !reflect.DeepEqual(run, want) {
			t.Errorf("test_add/y in %s: run %+v; want %+v", pkg, run, want)
		}
	}
}

// A unit planned by its top-level test's name is untimed when one of that
// test's data sets planned by their own names is, wherever the map has it
// (#1797).
func TestPassOnePlanMergedOwnNamedUntimed(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	x, y, z := mergedUnit("test_add/x", 10, time.Second), mergedUnit("test_add/y", 9, 0), mergedUnit("test_add/z", 9, 30*time.Second)
	for _, units := range [][]lang.Unit{{x, y, z}, {z, y, x}} {
		run := mergedPlan(t, m, units, []lang.UnitID{{".", "test_add"}, {".", "test_add/y"}, {".", "test_add/z"}})

		want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}}}
		if !reflect.DeepEqual(run, want) {
			t.Errorf("units %+v: run %+v; want %+v", units, run, want)
		}
	}
}

// The merged unit is untimed when one of its data sets is: the run's
// limit (roborev 2983).
func TestPassOnePlanMergedUntimed(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	for _, took := range [][2]time.Duration{{0, 30 * time.Second}, {time.Second, 0}} {
		run := mergedPlan(t, m, []lang.Unit{mergedUnit("test_add/x", 9, took[0]), mergedUnit("test_add/y", 10, took[1])}, nil)
		want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}}}
		if !reflect.DeepEqual(run, want) {
			t.Errorf("times %v: run %+v; want %+v", took, run, want)
		}
	}
}

// The merged unit failed while mapped when one of its data sets did: it
// covers every line (roborev 2983).
func TestPassOnePlanMergedFailed(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 3, Mutator: "statement/remove"}
	for failed := range 2 {
		units := []lang.Unit{mergedUnit("test_add/x", 9, time.Second), mergedUnit("test_add/y", 10, 30*time.Second)}
		units[failed].Failed = true

		run := mergedPlan(t, m, units, nil)

		want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}, Limit: runner.Limit(31 * time.Second), CPULimit: runner.Limit(31 * time.Second)}}
		if !reflect.DeepEqual(run, want) {
			t.Errorf("unit %d failed: run %+v; want %+v", failed, run, want)
		}
	}
}

// A data set of the least time, one nanosecond, is timed (roborev 2983).
func TestPassOnePlanMergedLeastTime(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}
	for _, took := range [][2]time.Duration{{time.Nanosecond, 30 * time.Second}, {30 * time.Second, time.Nanosecond}} {
		run := mergedPlan(t, m, []lang.Unit{mergedUnit("test_add/x", 9, took[0]), mergedUnit("test_add/y", 10, took[1])}, nil)
		limit := runner.Limit(30*time.Second + time.Nanosecond)
		want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add"}, Limit: limit, CPULimit: limit}}
		if !reflect.DeepEqual(run, want) {
			t.Errorf("times %v: run %+v; want %+v", took, run, want)
		}
	}
}

// A unit that may not run does not end the planned map: a passing data
// set after it is planned by its own name (roborev 2983).
func TestPassOnePlanMergedAfterFailing(t *testing.T) {
	m := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove"}

	run := mergedPlan(t, m, []lang.Unit{mergedUnit("test_add/x", 10, time.Second), mergedUnit("test_add/y", 10, 30*time.Second)}, []lang.UnitID{{".", "test_add/y"}})

	want := []lang.PassOneMutant{{Mutant: m, Tests: []string{"test_add/y"}, Limit: runner.Limit(30 * time.Second), CPULimit: runner.Limit(30 * time.Second)}}
	if !reflect.DeepEqual(run, want) {
		t.Errorf("run %+v; want %+v", run, want)
	}
}
