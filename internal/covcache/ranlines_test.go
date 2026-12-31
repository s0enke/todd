package covcache

import (
	"maps"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A unit ran a line of a file when one of its blocks there holds it, its
// first and last line too (#1000).
func TestRanLines(t *testing.T) {
	units := []lang.Unit{
		{Package: "p", Test: "TestA", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}},
		{Package: "p", Test: "TestB", Ran: []lang.Block{{File: "calc.go", From: 6, To: 8}}},
		{Package: "p", Test: "TestC", Ran: []lang.Block{{File: "other.go", From: 5, To: 6}}},
		{Package: "p", Test: "TestD", Ran: []lang.Block{{File: "calc.go", From: 9, To: 10}}},
		{Package: "p", Test: "TestE", Ran: []lang.Block{{File: "calc.go", From: 1, To: 2}}},
	}

	got := covermap.RanLines(units, "calc.go", map[int]bool{5: true, 6: true})

	if want := map[lang.UnitID]bool{{"p", "TestA"}: true, {"p", "TestB"}: true}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
