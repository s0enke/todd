package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A unit of another package early in the map leaves out only itself: the
// units after it still count.
func TestTestsRunningInSkipsOnlyOtherPackages(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": ".", "other": "other"},
		Units: []lang.Unit{
			{Package: "other", Test: "test_other", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}, Elapsed: time.Second},
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}, Elapsed: time.Second},
		},
	}

	got := TestsRunningIn(toy.Toy{}, runner.Config{}, cov, root, ".", "calc.toy", add, []string{"add"})

	if r, ok := got.(running); !ok || !slices.Equal(r.tests, []string{"test_add"}) {
		t.Errorf("got %#v, want a run of only test_add", got)
	}
}
