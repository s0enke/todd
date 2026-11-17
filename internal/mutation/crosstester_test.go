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

// crossTesting is toy whose mutation run of any package runs every
// package's tests (lang.CrossTester).
type crossTesting struct{ toy.Toy }

func (crossTesting) MutationRuns(string, string) bool { return true }

// An adapter whose mutation run runs other packages' tests keeps those
// that ran the functions too (#477): not only the package's own.
func TestTestsRunningInCrossTester(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{".": ".", "other": "other"},
		Units: []lang.Unit{
			{Package: "other", Test: "test_other", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}, Elapsed: time.Second},
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}, Elapsed: time.Second},
		},
	}

	got := TestsRunningIn(crossTesting{}, runner.Config{}, cov, root, ".", "calc.toy", add, []string{"add"})

	if r, ok := got.(running); !ok || !slices.Equal(r.tests, []string{"test_add", "test_other"}) {
		t.Errorf("got %#v, want a run of test_add and test_other", got)
	}
}
