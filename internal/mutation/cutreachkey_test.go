package mutation

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// The answers stored before the reruns alone (#2141) are keyed on the
// package's reach as those of a finished run are (#1391): after a run whose
// rerun alone was cut, a change outside the reach keeps them, and a change
// in it ends them.
func TestPassOneMappedByKeysTheAnswersOfACutRunOnTheReach(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change string
		second []string // the functions the run after the change runs
	}{
		{"production outside the reach", "other/other.toy", []string{"mul"}},
		{"production in the reach", "calc/util.toy", []string{"add", "mul", "sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if ran, want := cutRunsAround(t, tc.change), [][]string{{"add", "mul", "sub"}, tc.second}; !reflect.DeepEqual(ran, want) {
				t.Errorf("helper runs of %v; want %v", ran, want)
			}
		})
	}
}

// cutRunsAround are the functions of the helper runs of two mapped pass ones
// of calc, reaching calc alone, each cut in the rerun alone of mul's mutant;
// change is rewritten between them.
func cutRunsAround(t *testing.T, change string) [][]string {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      waitingCalc,
		"calc/util.toy":      "two() {\n\techo 2\n}\n",
		"calc/calc_test.toy": ". ./calc.toy\ntest_calc() {\n\t:\n}\n",
		"other/other.toy":    "one() {\n\techo 1\n}\n",
	})
	records := map[string]string{}
	for f, record := range waitingRecords {
		records[f] = strings.Replace(record, "calc.toy", "calc/calc.toy", 1)
	}
	var ran [][]string
	l := cutAlonePassOne{waitingPassOne{full: records}, &ran}
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	cov := lang.CoverageMap{
		Packages: map[string]string{"example/calc": "calc", "example/other": "other"},
		Units:    []lang.Unit{{Package: "example/calc", Test: "test_calc", Elapsed: time.Second, CPU: time.Second, Read: &lang.Reads{}}},
	}
	facts := SelectionFacts{
		Reach: map[string]map[string]bool{"calc": {"calc": true}},
		Built: map[string]bool{"calc/calc.toy": true, "calc/util.toy": true, "other/other.toy": true},
	}
	check := func() {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		targets := map[string]cycle.Target{"calc": {Funcs: []string{"add", "mul", "sub"}}}
		_, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(cov), l, c, root, nil, facts), c, root, map[string]string{}, func(lang.Mutant) bool {
			return true
		})
		if !strings.Contains(problem, "cut") {
			t.Fatalf("problem %q; want the rerun's", problem)
		}
	}
	check()
	if err := os.WriteFile(filepath.Join(root, change), []byte("changed() {\n\t:\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	check()
	return ran
}
