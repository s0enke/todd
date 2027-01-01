package mutation

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A package whose choice runs no test is listed too when the selection's
// language lists its own run's mutants, as in diff mode (#1791): no prepare
// run and no helper run, which would have no CPU limit. The package has a
// test file: without one, the helper checks the listing (#2130).
func TestPassOneByPassingNoneListsWithTheSelectionsListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": "test_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	var got lang.PassOneRun
	base := preparing{shardResolving{resolving{fingerprinted: fingerprinted{}}, filepath.Join(dir, "argvs")}, log, "echo 7 > pre"}
	l := listedPassOne{preparingPassOne{base, resolveRun{script: "exit 3"}}, "", &got}
	sl := setByLister{testsRunning{Language: l, script: "exit 3"}}
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, PassOne: true, Exec: runner.Exec{Events: &heard}}
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), sl, c, root, nil, SelectionFacts{Passing: []lang.UnitID{}})
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	left, problem := PassOneBy(runwire.Broker, git.Adapter{}, targets, l, s, c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if problem != "" || len(left) != 1 || left[0].ID != "L9" {
		t.Errorf("survivors %+v, problem %q; want L9 and none", left, problem)
	}
	if b, err := os.ReadFile(log); !os.IsNotExist(err) {
		t.Errorf("a test ran: %q", b)
	}
	if !reflect.DeepEqual(got, lang.PassOneRun{}) {
		t.Errorf("helper run %+v, want none", got)
	}
	if runs := plannedRuns(t, &heard); len(runs) != 1 || runs[0].Path != "listing" {
		t.Errorf("planned runs %+v; want one with path listing", runs)
	}
}
