package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A map moved through an edit that only deletes (#1026): each unit's lines
// of the file go to the lines they were kept at, a deleted line leaves,
// and the blocks of other files stay.
func TestKept(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{
		{Package: "p", Test: "TestA", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}},
		{Package: "p", Test: "TestB", Ran: []lang.Block{{File: "other.go", From: 5, To: 6}}},
		{Package: "p", Test: "TestC", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}, {File: "other.go", From: 1, To: 1}}},
	}}

	got := covermap.Kept(m, "calc.go", map[int]int{1: 1, 3: 3, 5: 4, 6: 5})

	want := []lang.Unit{
		{Package: "p", Test: "TestA", Ran: []lang.Block{{File: "calc.go", From: 3, To: 3}, {File: "calc.go", From: 4, To: 4}}},
		{Package: "p", Test: "TestB", Ran: []lang.Block{{File: "other.go", From: 5, To: 6}}},
		{Package: "p", Test: "TestC", Ran: []lang.Block{{File: "other.go", From: 1, To: 1}}},
	}
	if !slices.EqualFunc(got.Units, want, func(a, b lang.Unit) bool {
		return a.Package == b.Package && a.Test == b.Test && slices.Equal(a.Ran, b.Ran)
	}) {
		t.Errorf("got %v, want %v", got.Units, want)
	}
}
