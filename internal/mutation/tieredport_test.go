package mutation

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/runner"
)

// tieredKeyed is a toy whose run of units passes each of them and has their
// names in the argv.
type tieredKeyed struct{ fingerprinted }

func (tieredKeyed) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `for t in "$@"; do echo "pass $t"; done`, "sh"}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

// A miss says that a run follows (#1595): a mutant with a killer hint logs one
// for each of its runs and none for the question for the run without the hint.
// The next check takes that run and logs only the hit. In the tree of another
// root the runs of the check's root answer nothing (#1295).
func TestRunMutantLogsAMissForEachRun(t *testing.T) {
	root, other := caughtInRoot(t), caughtInRoot(t)
	k, cache := tieredKeyed{}, t.TempDir()
	units := []lang.Unit{{Package: "p", Test: "test_a", Elapsed: time.Second}, {Package: "p", Test: "test_b", Elapsed: time.Second}}
	full, hinted := covermap.PlanAgainst(units, lang.UnitID{}), covermap.PlanAgainst(units, lang.UnitID{"p", "test_b"})
	for _, tc := range []struct {
		name, in string
		plan     covermap.Plan
		want     []string
	}{
		{"with the hint", root, hinted, []string{"store miss test_b", "store miss test_a"}},
		{"without the hint", root, full, []string{"store miss test_a test_b"}},
		{"with the hint, all units stored", root, hinted, []string{"stored run test_a test_b"}},
		{"another root", other, full, nil},
	} {
		c := runner.LoadConfig()
		c.TestTimeout, c.Cache, c.Metrics = time.Minute, cache, filepath.Join(t.TempDir(), "metrics.jsonl")
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

		if survived, _, problem := runMutant(git.Adapter{}, k, c, tc.in, map[string]string{}, caughtInMutant("calc.toy:2"), tc.plan, full); !survived || problem != "" {
			t.Errorf("%s: survived %v, problem %q; want it alive", tc.name, survived, problem)
		}

		var got []string
		for _, rec := range toytest.Records(t, c.Metrics) {
			if rec["store"] != "units run" && rec["msg"] != "stored run" {
				continue
			}
			line := fmt.Sprint(rec["msg"])
			for _, word := range rec["argv"].([]any)[4:] {
				line += fmt.Sprint(" ", word)
			}
			got = append(got, line)
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: lines %q; want %q", tc.name, got, tc.want)
		}
	}
}
