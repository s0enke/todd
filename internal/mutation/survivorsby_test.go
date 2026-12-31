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

// survivorsBySeen is toy, keeping the tests of each run that names them.
type survivorsBySeen struct {
	toy.Toy
	runs *[][]string
}

func (l survivorsBySeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.runs = append(*l.runs, tests)
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// SurvivorsBy runs pass one against its selection's choice (#1362): the
// caller hands the Selection, not a mutator wrapping it.
func TestSurvivorsByRunsTheChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var runs [][]string
	l := survivorsBySeen{runs: &runs}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	SurvivorsBy(runwire.Broker, git.Adapter{}, l, BoundSelection(testruntest.MapOf(cov), l, c, root, nil, SelectionFacts{}), c, root, map[string]string{}, map[string]string{}, targets, func(lang.Mutant) bool {
		return true
	})

	if len(runs) == 0 || !slices.Equal(runs[0], []string{"test_add"}) {
		t.Errorf("runs of %q, want the first of test_add", runs)
	}
}
