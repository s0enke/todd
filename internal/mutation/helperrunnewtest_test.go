package mutation

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// answeringAgain is a test run port that answers a question that names units
// to run once more with again, and any other with first.
type answeringAgain struct{ first, again testrun.MapA }

func (p answeringAgain) Map(q testrun.MapQ) testrun.MapA {
	if len(q.Also) > 0 {
		return p.again
	}
	return p.first
}

// A helper run of selected tests stops a mutant at no less than Q84's rule
// on the times of the answer (#1903). The selection's map does not know a new
// test, so the selection's limits come from the package's other tests; a
// mutant cut short by them counts as detected, also when the new test asserts
// nothing. Limits of the selection that are longer stay.
func TestSetByAskingLimitsOfATestNewToTheMap(t *testing.T) {
	root := fixture.Committed(t, toolRoot)
	unit := func(test string, took time.Duration) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Elapsed: took, CPU: took}
	}
	of := func(units ...lang.Unit) lang.CoverageMap {
		return lang.CoverageMap{Packages: map[string]string{".": "."}, Units: units}
	}
	add, slow := unit("test_add", time.Second), unit("test_new", 16*time.Second)
	for _, tc := range []struct {
		name    string
		known   lang.CoverageMap
		passing []lang.UnitID
		port    answeringAgain
		want    time.Duration
	}{
		{"a slow test new to the map", of(add), []lang.UnitID{{".", "test_add"}, {".", "test_new"}}, answeringAgain{testrun.MapA{Map: of(add)}, testrun.MapA{Map: of(add, slow), Ran: []lang.Unit{slow}}}, runner.Limit(17 * time.Second)},
		{"a test faster than in the map", of(unit("test_add", 20*time.Second)), []lang.UnitID{{".", "test_add"}}, answeringAgain{first: testrun.MapA{Map: of(add)}}, runner.Limit(20 * time.Second)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, filepath.Join(dir, "log"), "echo 7 > pre"}
			var runs []lang.PassOneRun
			var reruns []lang.MutationRun
			l := answeredPassOne{recordingPassOne{deferringPassOne{preparingPassOne{base, nil}, &runs}, &reruns}}
			c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true}
			s := BoundSelection(testruntest.MapOf(tc.known), l, c, root, nil, SelectionFacts{Passing: tc.passing})

			set, problem := setByAsking(nil, tc.port, git.Adapter{}, l, s, c, parseStatus("e"), root, ".", nil, nil)

			wantE1AndT1(t, problem, set)
			if len(runs) != 2 {
				t.Fatalf("helper runs %+v; want the package's, then t1's rerun alone", runs)
			}
			for _, run := range runs {
				if run.Limit != tc.want || run.CPULimit != tc.want {
					t.Errorf("helper run (reruns %q) with limits %v and %v; want %v for both", run.Reruns, run.Limit, run.CPULimit, tc.want)
				}
			}
		})
	}
}
