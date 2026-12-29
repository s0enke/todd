package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// With a language whose mutation run runs other packages' tests
// (lang.CrossTester), those that ran funcs are chosen too (#477, #1330).
func TestSelectionForCrossTester(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
	ran := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	cov := lang.CoverageMap{Packages: map[string]string{".": ".", "other": "other"}, Units: []lang.Unit{
		{Package: "other", Test: "test_other", Elapsed: time.Second, Ran: ran},
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: ran},
	}}
	s := BoundSelection(testruntest.MapOf(cov), crossTesting{}, runner.Config{}, root, nil, SelectionFacts{})

	if got := s.For(".", []string{"add"}).Tests; !slices.Equal(got, []string{"test_add", "test_other"}) {
		t.Errorf("tests %q, want test_add and test_other", got)
	}
}
