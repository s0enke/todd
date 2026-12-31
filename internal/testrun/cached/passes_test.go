package cached

import (
	"maps"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/testrun"
)

// answeredRuns are runs with coverage that give a, whatever they are asked
// for, and keep what that was.
type answeredRuns struct {
	a     testrun.MapA
	asked *[]any
}

func (r answeredRuns) Units(root string, files map[string]string, only []lang.Unit) testrun.MapA {
	*r.asked = append(*r.asked, root, files, only)
	return r.a
}

// The passes of a coverage run are stored for the tree it ran on (Q98), its
// failures are not: one may be a panic, which a units run tells. Another
// root's tree has none stored (#1295). The run's answer stays as it is.
func TestPassesStoredKeepsOnlyThePassesOfItsRoot(t *testing.T) {
	t.Parallel()
	ran := []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "b", Failed: true}, {Package: "p", Test: "c"}}
	for _, tc := range []struct {
		name  string
		other bool
		want  map[lang.UnitID]bool
	}{
		{"the check's root", false, map[lang.UnitID]bool{{"p", "a"}: true, {"p", "c"}: true}},
		{"another root", true, map[lang.UnitID]bool{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			check, _ := checkOf(t)
			root := check.Root
			if tc.other {
				root = "/elsewhere"
			}
			files, only := map[string]string{"calc.toy": "sub\n"}, unitsOf("p", "a", "b", "c")
			inner := answeredRuns{a: testrun.MapA{Map: lang.CoverageMap{Units: ran}, Ran: ran}, asked: &[]any{}}

			a := PassesStored{Inner: inner, Check: check}.Units(root, files, only)

			if !reflect.DeepEqual(a, inner.a) || !reflect.DeepEqual(*inner.asked, []any{root, files, only}) {
				t.Errorf("asked %v and got %+v, want one run of %v and its answer", *inner.asked, a, []any{root, files, only})
			}
			known, _ := check.Take(testrun.UnitsQ{Root: check.Root, Files: files, Units: only})
			if !maps.Equal(known, tc.want) {
				t.Errorf("stored %v, want %v", known, tc.want)
			}
			if known, _ := check.Take(testrun.UnitsQ{Root: check.Root, Units: only}); len(known) != 0 {
				t.Errorf("stored %v for the tree without the files set, want nothing", known)
			}
		})
	}
}
