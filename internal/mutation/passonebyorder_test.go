package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/domainevent/domaineventtest"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// PassOneBy chooses for a package's functions once whatever their order in
// the target (#1362): SetBy asks For with them sorted, and a whole-package
// choice is told once.
func TestPassOneByChoosesOnceForUnsortedFuncs(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"})
	var heard domaineventtest.Memory
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Exec: runner.Exec{Events: &heard}}
	targets := map[string]cycle.Target{".": {Funcs: []string{"sub", "add"}}}
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), toy.Toy{}, c, root, nil, SelectionFacts{})

	PassOneBy(runwire.Broker, git.Adapter{}, targets, toy.Toy{}, s, c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if got := eventsOf[domainevent.TestsSelected](&heard); len(got) != 1 {
		t.Errorf("TestsSelected events %+v, want one", got)
	}
}
