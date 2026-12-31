package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// undeclaring is toy with a standing answer that stands no line for
// another, and counts its coverage-map runs.
type undeclaring struct {
	toy.Toy
	maps *int
}

func (undeclaring) StandingCommand([]lang.Line) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"true"}}
}

func (undeclaring) ParseStanding([]byte) (map[lang.Line]lang.Stand, error) {
	return map[lang.Line]lang.Stand{}, nil
}

func (u undeclaring) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*u.maps++
	return u.Toy.Units(limit, only)
}

// A test edit whose tests reach no declaration has none to judge (#911):
// no map of the tree after it, only the one before.
func TestNoDeclarationNoMapAfter(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := func(check string) string { return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n" }
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": tests(`[ "$(add 2 3)" = 5 ]`),
	})
	maps := 0

	missed, was, problem := declarationsIn(runwire.Broker, git.Adapter{}, undeclaring{maps: &maps}, headConfig(), root, "calc_test.toy", tests(`[ "$(add 3 2)" = 5 ]`), []string{"."})

	if len(missed) != 0 || len(was) != 0 || problem != "" || maps != 1 {
		t.Errorf("got %v %v %q, %d maps; want none, none, no problem, 1 map", missed, was, problem, maps)
	}
}
