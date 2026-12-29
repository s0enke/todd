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

// A unit that ran funcs and files of another dir or test files is picked
// whatever order its files come in (#1330): map order varies per call, so
// it is asked many times.
func TestSelectionForLooksAtEveryFileAUnitRan(t *testing.T) {
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":        add,
		"helper_test.toy": add,
		"other/other.toy": add,
	})
	blocks := func(files ...string) (b []lang.Block) {
		for _, f := range files {
			b = append(b, lang.Block{File: f, From: 1, To: 3})
		}
		return b
	}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_all", Elapsed: time.Second, Ran: blocks("other/other.toy", "helper_test.toy", "calc.toy")},
	}}
	s := BoundSelection(testruntest.MapOf(cov), toy.Toy{}, runner.Config{}, root, nil, SelectionFacts{})

	for range 32 {
		if got := s.For(".", []string{"add"}); !slices.Equal(got.Tests, []string{"test_all"}) {
			t.Fatalf("got %+v, want test_all", got)
		}
	}
}
