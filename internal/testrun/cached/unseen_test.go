package cached

import (
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// With no unit stale, a question of a tree that todd has not run asks the
// inner run for no unit: its problem and cause are the answer and no map is
// kept, else the answer is the kept map, moved to this tree and kept. Any
// other question runs nothing (#2065).
func TestMapsAsksForNoUnitOfAnUnseenTree(t *testing.T) {
	moved := calc(3, "sub", "add", "old") // two lines above: nothing stale
	movedUnits := []string{"p.TestAdd:3", "p.TestSub:7", "p.TestDiv:11", "q.TestOld"}
	builds := testrun.MapA{Map: lang.CoverageMap{Packages: packages}}
	noBuild := testrun.MapA{Problem: "no map", Cause: "compile-error"}
	for _, c := range []struct {
		name           string
		unseen         bool
		run            testrun.MapA
		asked          []string
		units          []string
		problem, cause string
		saved          bool
	}{
		{"unseen, it builds", true, builds, []string{"/root map[f:set] []"}, movedUnits, "", "", true},
		{"unseen, it does not build", true, noBuild, []string{"/root map[f:set] []"}, nil, "no map", "compile-error", false},
		{"not a start", false, noBuild, nil, movedUnits, "", "", true},
	} {
		t.Run(c.name, func(t *testing.T) {
			run := &cannedRun{a: c.run}
			store := &mapList{kept: []covcache.Cache{{Tree: was, Map: wasMap}}}
			m, _ := asking(moved, run, store)

			a := m.Map(testrun.MapQ{Root: "/root", Files: map[string]string{"f": "set"}, Unseen: c.unseen})

			if a.Problem != c.problem || a.Cause != c.cause || a.Ran != nil || !slices.Equal(names(a.Map.Units), c.units) {
				t.Errorf("got %+v, want units %v, problem %q, cause %q and none run", a, c.units, c.problem, c.cause)
			}
			if !slices.Equal(run.asked, c.asked) {
				t.Errorf("ran %q, want %q", run.asked, c.asked)
			}
			want := []covcache.Cache{{Tree: was, Map: wasMap}}
			if c.saved {
				want = slices.Insert(want, 0, covcache.Cache{Tree: moved, Map: a.Map})
			}
			if !reflect.DeepEqual(store.kept, want) {
				t.Errorf("kept %+v, want %+v", store.kept, want)
			}
		})
	}
}
