package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// A package without a CPU limit runs no helper, and the package after it
// still does (#1791).
func TestCaughtNoCPULimitOfOnePackage(t *testing.T) {
	c := runner.LoadConfig()
	c.PassOne = true
	l := newCaughtPassOne("printf 's m1\\n' > report")

	Caught(git.Adapter{}, l, c, map[string]string{".": ".", "other": "other"}, caughtInRoot(t), nil, []lang.Mutant{caughtInMutant("m1")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}, {Package: "other", Test: "test_add", CPU: time.Second}}
	})

	if !slices.Equal(*l.pkgs, []string{"other"}) {
		t.Errorf("helper runs of %v; want one, of other", *l.pkgs)
	}
}

// A package whose units have no CPU time runs no helper, and its
// PassOneCaught event says so (#1791): each mutant is a fallback, with the
// reason as the problem.
func TestCaughtLogsNoCPULimit(t *testing.T) {
	var heard domaineventtest.Memory
	c := runner.LoadConfig()
	c.PassOne = true
	c.Events = &heard

	Caught(git.Adapter{}, newCaughtPassOne(""), c, map[string]string{".": "."}, caughtInRoot(t), nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(lang.Mutant) []lang.Unit {
		return []lang.Unit{{Package: ".", Test: "test_add"}}
	})

	want := []domainevent.PassOneCaught{{Package: ".", Mutants: 2, Fallback: 2, Problem: "a test has no CPU time in the map"}}
	if got := eventsOf[domainevent.PassOneCaught](&heard); !slices.Equal(got, want) {
		t.Errorf("events %+v; want %+v, both mutants fallbacks for the missing CPU time", got, want)
	}
}
