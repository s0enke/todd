package mutation

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// addCaught is passTwoUnits whose runs fail while add's line is mutated:
// its tests catch a mutant of add, not one of sub.
type addCaught struct{ passTwoUnits }

func (k addCaught) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.caughtRuns(units)
}

func (k addCaught) FirstFailureCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return k.caughtRuns(units)
}

func (k addCaught) caughtRuns(units []lang.Unit) []string {
	script := `log=$1; shift; names=; r=pass
if [ "$(sed -n 2p calc.toy)" = ":" ]; then r=fail; fi
for t in "$@"; do names=$names+$t; echo "$r $t"; done
echo "units$names" >> "$log"`
	argv := []string{"sh", "-c", script, "sh", k.log}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// A detected mutant before a survivor leaves the survivor's record in the
// detection map (#658): a second pass runs it no more.
func TestPassTwoRecordsSurvivorsAfterADetectedMutant(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calcTest := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": calcTest,
	})
	caught := lang.Mutant{ID: "m1", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	survivor := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}
	k := addCaught{passTwoUnits{log: filepath.Join(t.TempDir(), "runs.log")}}
	c := runner.LoadConfig()
	c.Cache = t.TempDir()
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 6}}}}, Packages: map[string]string{".": "."}}
	pass := func(files map[string]string, mutants ...lang.Mutant) {
		t.Helper()
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}
		if _, _, problem := DetectedIn(base.Kept, git.Adapter{}, k, c, root, files, mutants, cov); problem != "" {
			t.Fatal(problem)
		}
	}
	pass(map[string]string{}, caught, survivor)
	before := runLines(t, k.log)

	pass(map[string]string{"calc_test.toy": calcTest + "# again\n"}, survivor)

	if got := runLines(t, k.log)[len(before):]; len(before) != 2 || !slices.Equal(got, nil) {
		t.Errorf("first pass ran %v, second %v; want two runs, then none", before, got)
	}
}
