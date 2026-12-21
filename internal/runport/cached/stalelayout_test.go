package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// laidOut is cached() with a Layout on each function.
func laidOut() covermap.Cache {
	c := keptOfCalc()
	c.Tree.Shapes["calc.go"].Funcs["Add"] = lang.Func{Body: "add1", Layout: "al1", From: 3, To: 5}
	c.Tree.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub1", Layout: "sl1", From: 7, To: 9}
	return c
}

// A function whose Body is equal and whose Layout differs moved its code's
// lines inside it: the map's lines of it no longer hold, so the units that
// ran it are stale, as for a changed body (#1648). A function that moved
// whole keeps its Layout and its units. A map from before Layout (none on
// its functions) is rebuilt whole, once: it fails closed.
func TestStaleLayout(t *testing.T) {
	for _, c := range []struct {
		name  string
		old   covermap.Cache
		sub   lang.Func // Sub now
		stale []string
		all   bool // rebuild the map
	}{
		{"a comment line inside", laidOut(), lang.Func{Body: "sub1", Layout: "sl2", From: 7, To: 10}, []string{"calc:TestSub"}, false},
		{"a blank line removed inside", laidOut(), lang.Func{Body: "sub1", Layout: "sl3", From: 7, To: 8}, []string{"calc:TestSub"}, false},
		{"both, the same span", laidOut(), lang.Func{Body: "sub1", Layout: "sl4", From: 7, To: 9}, []string{"calc:TestSub"}, false},
		{"a line above", laidOut(), lang.Func{Body: "sub1", Layout: "sl1", From: 8, To: 10}, nil, false},
		{"a map without Layout", keptOfCalc(), lang.Func{Body: "sub1", Layout: "sl1", From: 7, To: 9}, nil, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			now := laidOut().Tree
			now.Files["calc.go"] = "h2"
			now.Shapes["calc.go"].Funcs["Sub"] = c.sub

			stale, all := staleness.StaleThrough(c.old, now, "", nil)

			var got []string
			for _, u := range stale {
				got = append(got, u.Package+":"+u.Test)
			}
			if all != c.all || !all && !slices.Equal(got, c.stale) {
				t.Errorf("got %v all=%v, want %v all=%v", got, all, c.stale, c.all)
			}
		})
	}
}

// After a blank line removed inside Sub, the map without its stale units,
// moved to now's lines, has no block outside its function (#1648): the
// unit that ran Sub's last line re-runs before a reader takes its lines.
func TestMovedAfterLayoutKeepsBlocksInTheirFunction(t *testing.T) {
	old := laidOut()
	old.Map.Units[1].Ran = []lang.Block{{File: "calc.go", From: 8, To: 9}}
	now := laidOut().Tree
	now.Files["calc.go"] = "h2"
	now.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub1", Layout: "sl3", From: 7, To: 8}

	stale, _ := staleness.StaleThrough(old, now, "", nil)
	m := staleness.Moved(covermap.Forget(old.Map, stale), old.Tree, now)

	for _, u := range m.Units {
		for _, b := range u.Ran {
			in := false
			for _, f := range now.Shapes[b.File].Funcs {
				in = in || f.From <= b.From && b.To <= f.To
			}
			if !in {
				t.Errorf("%s: block %+v outside its function", u.Test, b)
			}
		}
	}
}
