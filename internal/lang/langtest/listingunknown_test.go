package langtest

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/corpus"
	"github.com/s0enke/todd/internal/lang/toy"
)

// reachUnknown is toy that can't tell any package's reach.
type reachUnknown struct{ toy.Toy }

func (reachUnknown) TestDepDirs([]byte, string) (map[string]bool, error) { return nil, nil }

// A row that says no package is in a dir fails an adapter that can't tell
// its reach (#1391): unknown, nil, is not empty. An adapter that knows
// there is none passes.
func TestCheckListingUnknownReachIsNotEmpty(t *testing.T) {
	t.Setenv("TODD_EXEC", "")
	r := Row{
		Name: "s/step1", Want: "green",
		Files: map[string]string{"calc.toy": calc, "calc_test.toy": calcTest},
		Step:  corpus.Change{File: "calc.toy", Append: "# a comment\n"},
		Reach: map[string][]string{"geo": {}},
	}

	if err := r.Check(toy.Toy{}, t.TempDir(), nil); err != nil {
		t.Errorf("no package in geo: %v", err)
	}
	if err := r.Check(reachUnknown{}, t.TempDir(), nil); err == nil || !strings.Contains(err.Error(), `s/step1: reach of "geo": unknown, want []`) {
		t.Errorf("an unknown reach: got %v, want an error that says so", err)
	}
}
