package testedit

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/testrun/testruntest"
	"github.com/s0enke/todd/internal/vcs"
)

// oneMaps is a broker that answers each question with maps.
type oneMaps struct{ maps testrun.Maps }

func (b oneMaps) For(vcs.VCS, lang.Language, runner.Config) testrun.Maps { return b.maps }

// Covered takes its coverage map from the broker that it gets (#1728). The
// map in memory says that test_sub ran the changed helper, and a coverage
// run for a map of its own would fail.
func TestCoveredTakesItsMapFromTheBroker(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":         calcToy,
		"helpers_test.toy": "eq() {\n\t[ \"$1\" = \"$2\" ] || return 1\n}\n",
		"calc_test.toy":    ". ./calc.toy\ntest_add() {\n\tadd 1 2\n}\ntest_sub() {\n\tsub 3 2\n}\n",
	})
	maps := &testruntest.Maps{A: testrun.MapA{Map: lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "helpers_test.toy", From: 1, To: 3}}},
		},
	}}}
	var ran []string
	l := toyCovering{toyEdit: toyEdit{e: lang.TestFileEdit{Helpers: map[int]bool{1: true, 2: true, 3: true}}}, mapFails: true, ran: &ran}

	_, problem := Covered(oneMaps{maps}, git.Adapter{}, l, runner.LoadConfig(), root, ".", "helpers_test.toy", "eq() {\n\t[ \"$1\" = \"$2\" ] || :\n}\n")

	if problem != "" || !slices.Equal(ran, []string{"test_sub"}) {
		t.Errorf("ran %v, problem %q; want the coverage of test_sub", ran, problem)
	}
	if want := []testrun.MapQ{{Root: root}}; !reflect.DeepEqual(maps.Asked, want) {
		t.Errorf("asked %+v, want %+v", maps.Asked, want)
	}
}
