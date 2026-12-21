package cached

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/staleness"
)

// A test the tree no longer has is not affected (#619, Q90): neither when it
// ran the changed code, nor when it failed at HEAD, nor its data sets. Its
// package lost it: when it alone was affected, none is, not all.
func TestAffectedLeavesOutGoneTests(t *testing.T) {
	for _, c := range []struct {
		name   string
		cache  func(*covermap.Cache)
		change func(*covermap.Tree)
	}{
		{"it ran the changed code", func(*covermap.Cache) {}, func(n *covermap.Tree) {
			n.Files["calc.go"] = "h2"
			n.Shapes["calc.go"].Funcs["Sub"] = lang.Func{Body: "sub2", From: 7, To: 10}
		}},
		{"it failed", func(c *covermap.Cache) { c.Map.Units[1].Failed = true }, func(*covermap.Tree) {}},
		{"the map had only it", func(c *covermap.Cache) { c.Map.Units = c.Map.Units[1:]; c.Map.Units[0].Failed = true }, func(*covermap.Tree) {}},
	} {
		t.Run(c.name, func(t *testing.T) {
			old := keptOfCalc()
			old.Map.Units = append(old.Map.Units, lang.Unit{Package: "calc", Test: "TestSub/small", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}})
			c.cache(&old)
			now := keptOfCalc().Tree
			now.Files["calc_test.go"] = "t2"
			now.Tests["calc_test.go"] = covermap.TestFile{NonTests: "n1", Tests: map[string]string{"TestAdd": "ta1"}}
			c.change(&now)

			units := staleness.AffectedThrough(old, now, "", nil, func() (map[string][]string, map[string][]string) {
				return nil, nil
			})

			if units == nil || slices.ContainsFunc(units, func(u lang.Unit) bool { return u.Test != "TestAdd" }) {
				t.Errorf("got %+v (all: %v), want none of TestSub", units, units == nil)
			}
		})
	}
}
