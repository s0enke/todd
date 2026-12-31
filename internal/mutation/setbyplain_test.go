package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// setByPlain is toy without TestsMutation, keeping whether its own
// mutation run was asked for.
type setByPlain struct {
	lang.Language
	ran *bool
}

func (l setByPlain) Mutation(dir string, funcs []string) ([]string, string) {
	*l.ran = true
	return l.Language.Mutation(dir, funcs)
}

// A language that cannot run only some tests runs its own mutation run
// through SetBy (#497, #1362), even with the passing units given.
func TestSetByRunsAPlainLanguagesOwnRun(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	var ran bool
	l := setByPlain{toy.Toy{}, &ran}
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	s := BoundSelection(testruntest.MapOf(cov), l, c, root, nil, SelectionFacts{Passing: []lang.UnitID{{".", "test_add"}}})

	if _, problem := SetBy(runwire.Broker, git.Adapter{}, l, s, c, l.ParseSurvivors, root, ".", nil, []string{"add"}); problem != "" {
		t.Fatal(problem)
	}

	if !ran {
		t.Error("the language's own mutation run did not run")
	}
}
