package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// statsPassOne is caughtPassOne whose reports carry pass-one stats with one
// type-check-removed mutant (#1169).
type statsPassOne struct{ caughtPassOne }

func (statsPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{Reruns: 2, TypeCheckRemoved: 1, TypeCheckRemovedMutants: []lang.PassOneRemoved{{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2"}}}
}

// Each pass-one run of Caught that reads emits the helper's stats and one
// MutantRemovedByTypeCheck per removed mutant, as SetBy does (#1169); a
// failed run emits neither.
func TestCaughtInLogsPassOneStats(t *testing.T) {
	root := caughtInRoot(t)
	units := map[string][]lang.Unit{"m1": {{Package: ".", Test: "test_weak"}}, "m2": {{Package: ".", Test: "test_add"}}}
	mutants := []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}
	for _, tc := range []struct {
		script string
		events int
	}{
		{"printf 'k m1\\n' > report", 1},
		{"exit 3", 0},
	} {
		var heard domaineventtest.Memory
		c := runner.LoadConfig()
		c.PassOne = true
		c.Events = &heard

		_, _ = caughtWithCPU(git.Adapter{}, statsPassOne{newCaughtPassOne(tc.script)}, c, map[string]string{".": "."}, root, nil, mutants, func(m lang.Mutant) []lang.Unit { return units[m.ID] })

		stats, removed := eventsOf[domainevent.PassOneStatsRead](&heard), eventsOf[domainevent.MutantRemovedByTypeCheck](&heard)
		if len(stats) != tc.events || len(removed) != tc.events {
			t.Fatalf("%s: %d stats events, %d removed events; want %d each", tc.script, len(stats), len(removed), tc.events)
		}
		if tc.events == 0 {
			continue
		}
		if s := stats[0]; s.Package != "." || s.Reruns != 2 || s.TypeCheckRemoved != 1 {
			t.Errorf("%s: stats event %+v; want package ., 2 reruns, 1 removed", tc.script, s)
		}
		if want := (domainevent.MutantRemovedByTypeCheck{Package: ".", File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2"}); removed[0] != want {
			t.Errorf("%s: removed event %+v; want %+v", tc.script, removed[0], want)
		}
	}
}
