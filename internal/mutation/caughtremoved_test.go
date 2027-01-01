package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// removedPassOne is caughtPassOne whose reports name m2 as removed by the
// type check (#1169).
type removedPassOne struct{ caughtPassOne }

func (removedPassOne) PassOneStats([]byte) lang.PassOneStats {
	return lang.PassOneStats{TypeCheckRemoved: 1, TypeCheckRemovedMutants: []lang.PassOneRemoved{{File: "calc.toy", Line: 2, Mutator: "statement/remove", ID: "m2"}}}
}

// A mutant pass one's type check removed does not compile, so Caught counts
// it caught without its own run (#1169): m2's own run against test_weak would
// survive. m1 after it is still decided by the report. The PassOneCaught
// event counts m2 as removed, not as a fallback.
func TestCaughtInTypeCheckRemoved(t *testing.T) {
	root := caughtInRoot(t)
	weak := []lang.Unit{{Package: ".", Test: "test_weak"}}
	var heard domaineventtest.Memory
	c := runner.LoadConfig()
	c.PassOne = true
	c.Events = &heard

	got, problem := caughtWithCPU(git.Adapter{}, removedPassOne{newCaughtPassOne("printf 'k m1\\n' > report")}, c, map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m2"), caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit { return weak })

	if problem != "" || !slices.Equal(got, []bool{true, true}) {
		t.Errorf("caught %v, problem %q; want [true true], m2 caught as removed", got, problem)
	}
	events := eventsOf[domainevent.PassOneCaught](&heard)
	if len(events) != 1 {
		t.Fatalf("%d PassOneCaught events; want 1", len(events))
	}
	if e := events[0]; e.Killed != 1 || e.Survived != 0 || e.Removed != 1 || e.Fallback != 0 {
		t.Errorf("event %+v; want 1 killed, 0 survived, 1 removed, 0 fallback", e)
	}
}
