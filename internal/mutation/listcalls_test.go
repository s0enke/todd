package mutation

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// failingCallsLister is toy whose listing of the calls fails.
type failingCallsLister struct{ toy.Toy }

func (failingCallsLister) TestCallsCommand([]string) []string {
	return []string{"sh", "-c", "exit 3"}
}

// unparsedCallsLister is toy whose listing of the calls does not parse.
type unparsedCallsLister struct{ toy.Toy }

func (unparsedCallsLister) ParseTestCalls([]string, []byte) (map[string]map[string]map[lang.Function]bool, error) {
	return map[string]map[string]map[lang.Function]bool{"calc": {}}, errors.New("unparsable listing")
}

// callslessLister is an adapter that lists the reach, but not what a test could
// call.
type callslessLister struct {
	lang.Language
	lang.TestDepDirser
}

// The facts of the function key come from one listing of the tree of the run
// (#2069): of root with the files of the run over it. They are unknown if the
// adapter does not give them, if the listing fails or does not parse, and, with
// no run, if no target can have the key.
func TestListCalls(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo 5\n}\n",
		"calc/calc_test.toy": ". ./calc/calc.toy\ntest_add() {\n\tadd\n}\n",
		"lib/lib.toy":        "used() {\n\techo 1\n}\n",
	})
	edited := map[string]string{"calc/calc_test.toy": ". ./calc/calc.toy\n. ./lib/lib.toy\ntest_used() {\n\tused\n}\n"}
	for _, tc := range []struct {
		name string
		l    lang.Language
		dirs []string
		want Calls
	}{
		{"known", toy.Toy{}, []string{".", "calc"}, Calls{
			Of: map[string]map[string]map[lang.Function]bool{
				".":    {},
				"calc": {"test_used": {{File: "lib/lib.toy", Name: "used"}: true}},
			},
			Reach: map[string]map[string]bool{".": {}, "calc": {"calc": true, "lib": true}},
			Built: map[string]bool{"calc/calc.toy": true, "lib/lib.toy": true},
		}},
		{"no target", toy.Toy{}, nil, Calls{}},
		{"only the root package", toy.Toy{}, []string{"."}, Calls{}},
		{"no such fact", callslessLister{toy.Toy{}, toy.Toy{}}, []string{"calc"}, Calls{}},
		{"the listing fails", failingCallsLister{}, []string{"calc"}, Calls{}},
		{"the listing does not parse", unparsedCallsLister{}, []string{"calc"}, Calls{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			targets := map[string]cycle.Target{}
			for _, d := range tc.dirs {
				targets[d] = cycle.Target{}
			}

			got := ListCalls(git.Adapter{}, tc.l, runner.Config{TestTimeout: time.Minute}, root, edited, targets)

			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("calls %v, want %v", got, tc.want)
			}
		})
	}
}

// A package that runs whole does not go through the detection map, so there is
// no listing for it alone (#2069).
func TestListCallsListsNothingForAPackageThatRunsWhole(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc/calc.toy":      "add() {\n\techo 5\n}\n",
		"calc/calc_test.toy": ". ./calc/calc.toy\ntest_add() {\n\tadd\n}\n",
	})

	got := ListCalls(git.Adapter{}, toy.Toy{}, runner.Config{TestTimeout: time.Minute}, root, nil, map[string]cycle.Target{".": {}, "calc": {Whole: true}})

	if !reflect.DeepEqual(got, Calls{}) {
		t.Errorf("calls %v, want none", got)
	}
}
