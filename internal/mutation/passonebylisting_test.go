package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// passOneByLister is toy that lists its run's mutants itself, as diff
// mode's language does: its listing lists sub's alone.
type passOneByLister struct{ toy.Toy }

func (passOneByLister) Listing() lang.Language { return passOneBySub{} }

// passOneBySub is toy listing sub's mutants for any functions.
type passOneBySub struct{ toy.Toy }

func (passOneBySub) Mutation(dir string, _ []string) ([]string, string) {
	return toy.Toy{}.MutantList(dir, []string{"sub"})
}

// A package whose choice runs no test lists its mutants, all surviving,
// with the listing of the selection's language (#1236, #1362): in diff
// mode that is the changed lines, never the base language's whole
// package.
func TestPassOneByListsNoneWithTheSelectionsListing(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), passOneByLister{}, c, root, nil, SelectionFacts{Passing: []lang.UnitID{}})

	left, problem := PassOneBy(runwire.Broker, git.Adapter{}, targets, toy.Toy{}, s, c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if lines := lineNumbers(left); problem != "" || !slices.Equal(lines, []int{5}) {
		t.Errorf("survivors on lines %v, problem %q; want sub's line 5 from the selection's listing", lines, problem)
	}
}
