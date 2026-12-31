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

// passOneMappedBySeen is toy, keeping the tests and limit its mutation run
// gets.
type passOneMappedBySeen struct {
	toy.Toy
	tests *[]string
	limit *time.Duration
}

func (l passOneMappedBySeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.tests, *l.limit = tests, limit
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// PassOneMappedBy runs a package's mutants against its selection's choice
// (#1362): the caller hands the Selection, not a mutator wrapping it.
func TestPassOneMappedByRunsTheChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var tests []string
	var limit time.Duration
	l := passOneMappedBySeen{tests: &tests, limit: &limit}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(cov), l, c, root, nil, SelectionFacts{}), c, root, map[string]string{}, func(lang.Mutant) bool {
		return true
	})

	if !slices.Equal(tests, []string{"test_add"}) || limit != runner.Limit(time.Second) {
		t.Errorf("run of %q under %s, want test_add under %s", tests, limit, runner.Limit(time.Second))
	}
}
