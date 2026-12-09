package mutation

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A run of only the tests that ran funcs carries the map it chose them from,
// so pass one plans each mutant against its own covering tests (#1094).
func TestTestsRunningInCarriesCoverage(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
	}

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc.toy", prod, []string{"add"})

	if r, ok := got.(coveredRun); !ok || !reflect.DeepEqual(r.CoverageMap(), cov) {
		t.Errorf("got %#v, want a run carrying the map", got)
	}
}

// unselecting is toy.Toy without TestsMutation: it cannot run only some tests.
type unselecting struct{ lang.Language }

// An adapter that cannot run only some tests stays itself, map or not (#497).
func TestTestsRunningInLeavesUnselectingAlone(t *testing.T) {
	prod := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": prod})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}},
	}
	l := unselecting{toy.Toy{}}

	if got := TestsRunningIn(l, runner.Config{}, cov, root, ".", "calc.toy", prod, []string{"add"}); got != lang.Language(l) {
		t.Errorf("got %#v, want the adapter itself", got)
	}
}
