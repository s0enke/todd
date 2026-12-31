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

// unstanding is toy, which has no standing answer, and counts its
// coverage-map runs.
type unstanding struct {
	toy.Toy
	maps *int
}

func (u unstanding) Units(limit time.Duration, only []lang.Unit) *lang.Analysis {
	*u.maps++
	return u.Toy.Units(limit, only)
}

// A language with no standing answer has no declaration to judge (#855):
// declarationsIn builds no map for it (#1554).
func TestDeclarationsWithoutStandingBuildNoMap(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	tests := func(check string) string { return ". ./calc.toy\ntest_add() {\n\t" + check + "\n}\n" }
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": tests(`[ "$(add 2 3)" = 5 ]`),
	})
	maps := 0

	missed, was, problem := declarationsIn(runwire.Broker, git.Adapter{}, unstanding{maps: &maps}, headConfig(), root, "calc_test.toy", tests(`[ "$(add 3 2)" = 5 ]`), []string{"."})

	if len(missed) != 0 || len(was) != 0 || problem != "" || maps != 0 {
		t.Errorf("got %v %v %q, %d maps; want none, none, no problem, no map", missed, was, problem, maps)
	}
}
