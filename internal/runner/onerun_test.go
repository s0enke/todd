package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

// echoUnits is Go whose coverage map run prints one unit for each unit it
// is asked for, TestAdd and TestSub when asked for all, instead of running
// a toolchain. It records what each run was asked for.
type echoUnits struct {
	golang.Go
	asked *[][]string
}

func (k echoUnits) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	names := []string{"TestAdd", "TestSub"}
	if only != nil {
		names = nil
		for _, u := range only {
			names = append(names, u.Test)
		}
	}
	*k.asked = append(*k.asked, names)
	units := ""
	for i, n := range names {
		if i > 0 {
			units += ","
		}
		units += `{"Package":"example.com/calc","Test":"` + n + `"}`
	}
	return &lang.Analysis{Argv: []string{"printf", "%s", `{"Units":[` + units + `],"Packages":{"example.com/calc":"."}}`}}
}

// A coverage run also runs the units it is given, once each with the map's
// stale ones (Q91, #548), and says which units it ran: their results are
// the tree's. Given all, or without a map yet, it runs every unit.
func TestCoverageRunRunsGivenUnits(t *testing.T) {
	sub := lang.Unit{Package: "example.com/calc", Test: "TestSub"}
	for _, tc := range []struct {
		name  string
		units []lang.Unit
		every bool
		fresh bool // no map yet
		asked []string
		ran   []string
	}{
		{"none stale, none given", nil, false, false, nil, nil},
		{"one given", []lang.Unit{sub, sub}, false, false, []string{"TestSub"}, []string{"TestSub"}},
		{"all", []lang.Unit{sub}, true, false, []string{"TestAdd", "TestSub"}, []string{"TestAdd", "TestSub"}},
		{"no map yet", []lang.Unit{sub}, false, true, []string{"TestAdd", "TestSub"}, []string{"TestAdd", "TestSub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"go.mod":       "module example.com/calc\n\ngo 1.24\n",
				"calc.go":      "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
				"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n\nfunc TestSub(t *testing.T) {}\n",
			})
			var asked [][]string
			l, c := echoUnits{asked: &asked}, LoadConfig()
			if _, _, problem := CoverageMap(l, c, root, nil); !tc.fresh && problem != "" { // the map: nothing stale after it
				t.Fatal(problem)
			}
			if tc.fresh {
				t.Setenv("XDG_CACHE_HOME", t.TempDir())
			}
			asked = nil

			m, ran, timedOut, problem := CoverageRun(l, c, root, nil, tc.units, tc.every)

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
