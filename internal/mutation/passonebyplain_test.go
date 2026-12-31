package mutation

import (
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

// passOneByPlain is toy without TestsMutation, keeping whether its own
// mutation run was asked for.
type passOneByPlain struct {
	lang.Language
	ran *bool
}

func (l passOneByPlain) Mutation(dir string, funcs []string) ([]string, string) {
	*l.ran = true
	return l.Language.Mutation(dir, funcs)
}

// A language that cannot run only some tests runs its own mutation run in
// PassOneBy (#497, #1362), even where no unit passes: it has no run of no
// test to list instead.
func TestPassOneByRunsAPlainLanguagesOwnRun(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	var ran bool
	l := passOneByPlain{toy.Toy{}, &ran}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := BoundSelection(testruntest.MapOf(lang.CoverageMap{}), l, c, root, nil, SelectionFacts{Passing: []lang.UnitID{}})

	PassOneBy(runwire.Broker, git.Adapter{}, targets, l, s, c, root, nil, func(lang.Mutant) bool {
		return true
	})

	if !ran {
		t.Error("the language's own mutation run did not run")
	}
}
