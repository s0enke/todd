package runwire

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A coverage run also runs the units it is given, once each with the map's
// stale ones (Q91, #548), and says which units it ran: their results are
// the tree's. Given all, or without a map yet, it runs every unit.
func TestCoverageRunRunsGivenUnits(t *testing.T) {
	sub := lang.Unit{Package: ".", Test: "test_sub"}
	for _, tc := range []struct {
		name  string
		units []lang.Unit
		every bool
		fresh bool // no map yet
		asked []string
		ran   []string
	}{
		{"none stale, none given", nil, false, false, nil, nil},
		{"one given", []lang.Unit{sub, sub}, false, false, []string{"test_sub"}, []string{"test_sub"}},
		{"all", []lang.Unit{sub}, true, false, []string{"test_add", "test_sub"}, []string{"test_add", "test_sub"}},
		{"no map yet", []lang.Unit{sub}, false, true, []string{"test_add", "test_sub"}, []string{"test_add", "test_sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t:\n}\ntest_sub() {\n\t:\n}\n",
			})
			var asked [][]string
			l, c := echoUnits{asked: &asked}, runner.LoadConfig()
			if _, _, problem := runner.CoverageMap(git.Adapter{}, l, c, root, nil); !tc.fresh && problem != "" { // the map: nothing stale after it
				t.Fatal(problem)
			}
			if tc.fresh {
				t.Setenv("XDG_CACHE_HOME", t.TempDir())
			}
			asked = nil

			m, ran, timedOut, problem := runner.CoverageRun(git.Adapter{}, l, c, root, nil, tc.units, tc.every)

			var names []string
			for _, u := range ran {
				names = append(names, u.Test)
			}
			if problem != "" || timedOut || len(m.Units) != 2 || !slices.Equal(names, tc.ran) || len(asked) > 1 || len(asked) == 1 && !slices.Equal(asked[0], tc.asked) || len(asked) == 0 && tc.asked != nil {
				t.Errorf("map %v, ran %v, asked %v, timed out %v, problem %q; want ran %v, asked once for %v", m.Units, names, asked, timedOut, problem, tc.ran, tc.asked)
			}
		})
	}
}

// echoUnits is toy whose coverage map run prints one unit for each unit it
// is asked for, test_add and test_sub when asked for all, instead of running
// a toolchain. It records what each run was asked for.
type echoUnits struct {
	toy.Toy
	asked *[][]string
}

func (k echoUnits) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	names := []string{"test_add", "test_sub"}
	if only != nil {
		names = nil
		for _, u := range only {
			names = append(names, u.Test)
		}
	}
	*k.asked = append(*k.asked, names)
	units := ""
	for _, n := range names {
		units += "pass " + n + "\n"
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", units}}
}
