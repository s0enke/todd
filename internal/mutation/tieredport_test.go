package mutation

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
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
		c.TestTimeout, c.Cache = time.Minute, cache
		heard := hear(&c)
		c.Outcomes = &runner.OutcomeCache{Lang: k, Root: root}

		if survived, _, problem := runMutant(git.Adapter{}, k, c, tc.in, map[string]string{}, caughtInMutant("calc.toy:2"), tc.plan, full); !survived || problem != "" {
			t.Errorf("%s: survived %v, problem %q; want it alive", tc.name, survived, problem)
		}

		var got []string
		tell := func(what string, argv []string) {
			got = append(got, what+" "+strings.Join(argv[4:], " "))
		}
		for _, e := range heard.Events() {
			switch e := e.(type) {
			case domainevent.StoreMissOfRun:
				if e.Store == "units run" {
					tell("store miss", e.Argv)
				}
			case domainevent.StoreHitOfRun:
				if e.Store == "units run" {
					tell("store hit", e.Argv)
				}
			case domainevent.StoredRunTaken:
				tell("stored run", e.Argv)
			}
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: events %q; want %q", tc.name, got, tc.want)
		}
	}
}
