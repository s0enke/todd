package covcache

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A map moved through an edit keeps what a child process ran (#1740).
func TestKeptChild(t *testing.T) {
	m := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "TestA", Ran: []lang.Block{
		{File: "calc.go", From: 3, To: 3, Child: true},
		{File: "calc.go", From: 5, To: 5},
	}}}}

	got := covermap.Kept(m, "calc.go", map[int]int{3: 2, 5: 4}).Units[0].Ran

	if want := []lang.Block{{File: "calc.go", From: 2, To: 2, Child: true}, {File: "calc.go", From: 4, To: 4}}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
