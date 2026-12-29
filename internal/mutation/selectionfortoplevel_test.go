package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A unit that ran a line outside every function (ChangedFuncs names none)
// may have run funcs, so it is chosen (#1330, as RunningFuncUnits since
// #1319): test_limit ran only LIMIT=10, which add reads.
func TestSelectionForChoosesAUnitThatRanTopLevelLines(t *testing.T) {
	prod := "LIMIT=10\n\nadd() {\n\techo $(($1 + $2 + LIMIT - 10))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 3, To: 5}}},
		{Package: ".", Test: "test_limit", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 1}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_add", "test_limit"}) {
		t.Errorf("tests %q, want test_add and test_limit", got)
	}
}
