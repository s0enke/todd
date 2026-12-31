package cached

import (
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/savedby"
	"github.com/s0enke/todd/internal/testrun"
)

// The hit line of a coverage run counts the passes it takes by the clone that
// stored them, and not a stored failure, which it leaves to the run (#2084).
func TestAHitOfACoverageRunCountsTheClones(t *testing.T) {
	t.Parallel()
	add, div := lang.UnitID{"p", "TestAdd"}, lang.UnitID{"p", "TestDiv"}
	for _, tc := range []struct {
		name  string
		whose map[lang.UnitID]savedby.Clone
		fails bool // TestDiv
		want  string
	}{
		{"its own and another clone's", map[lang.UnitID]savedby.Clone{add: savedby.Own, div: savedby.Other}, false, "hits 2 runs 0 own_clone 1 other_clone 1"},
		{"another clone's and one without a clone", map[lang.UnitID]savedby.Clone{add: savedby.Other, div: savedby.Unknown}, false, "hits 2 runs 0 other_clone 1"},
		{"its own, and a failure of another clone", map[lang.UnitID]savedby.Clone{add: savedby.Own, div: savedby.Other}, true, "hits 1 runs 1 own_clone 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			run := &cannedRun{a: testrun.MapA{Map: lang.CoverageMap{Units: []lang.Unit{ran("TestDiv", 11)}, Packages: packages}}}
			store := &mapList{kept: []covermap.Taken{{Tree: was, Map: lang.CoverageMap{Units: wasMap.Units, Packages: packages}}}}
			m, lines := asking(calc(3, "sub", "add", "old"), run, store)
			m.Take = func(testrun.MapQ, []lang.Unit) (map[lang.UnitID]bool, map[lang.UnitID]savedby.Clone) {
				return map[lang.UnitID]bool{add: true, div: !tc.fails}, tc.whose
			}

			m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Also: []lang.Unit{{Package: "p", Test: "TestAdd"}, {Package: "p", Test: "TestDiv"}}})

			hit := slices.DeleteFunc(slices.Clone(*lines), func(l string) bool { return !strings.HasPrefix(l, "store hit") })
			if want := []string{"store hit [store tests " + tc.want + "]"}; !slices.Equal(hit, want) {
				t.Errorf("logged %q, want %q", hit, want)
			}
		})
	}
}
