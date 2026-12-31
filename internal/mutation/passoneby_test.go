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

// passOneBySeen is toy, keeping the tests of each run that names them.
type passOneBySeen struct {
	toy.Toy
	runs *[][]string
}

func (l passOneBySeen) TestsMutation(dir string, funcs, tests []string, limit time.Duration) ([]string, string) {
	*l.runs = append(*l.runs, tests)
	return l.Toy.TestsMutation(dir, funcs, tests, limit)
}

// PassOneBy runs each package's functions against For's choice (#1362).
func TestPassOneByRunsTheChoice(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
		{Package: ".", Test: "test_sub", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 4, To: 6}}},
	}}
	var runs [][]string
	l := passOneBySeen{runs: &runs}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	PassOneBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(cov), l, c, root, nil, SelectionFacts{}), c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if len(runs) == 0 || !slices.Equal(runs[0], []string{"test_add"}) {
		t.Errorf("runs of %q, want the first of test_add", runs)
	}
}
