package mutation

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The tests that reach a mutant through a child process (#1740) are those
// whose child ran its line, each name once. Of a unit that ran the line in no
// block (a declaration, or a line another stands for), any block a child ran
// counts, as the map cannot tell which process reached it.
func TestByChild(t *testing.T) {
	own := func(from, to int) lang.Block { return lang.Block{File: "./calc.go", From: from, To: to} }
	child := func(from, to int) lang.Block {
		return lang.Block{File: "./calc.go", From: from, To: to, Child: true}
	}
	for _, tc := range []struct {
		name string
		ran  []lang.Block
		want bool
	}{
		{"no block", nil, false},
		{"own process", []lang.Block{own(2, 4)}, false},
		{"child, first line", []lang.Block{child(3, 5)}, true},
		{"child, last line", []lang.Block{child(1, 3)}, true},
		{"both", []lang.Block{own(2, 4), child(2, 4)}, true},
		{"own process here, child after", []lang.Block{own(2, 4), child(4, 6)}, false},
		{"own process here, child before", []lang.Block{child(1, 2), own(2, 4)}, false},
		{"own process here, child in another file", []lang.Block{own(2, 4), {File: "sub.go", From: 2, To: 4, Child: true}}, false},
		{"own process elsewhere", []lang.Block{own(7, 9)}, false},
		{"child elsewhere", []lang.Block{own(7, 9), child(10, 12)}, true},
	} {
		units := []lang.Unit{{Test: "TestA", Ran: tc.ran}, {Test: "TestB", Ran: []lang.Block{own(3, 3)}}, {Test: "TestA", Ran: tc.ran}}

		got := byChild(units, lang.Mutant{File: "calc.go", Line: 3})

		var want []string
		if tc.want {
			want = []string{"TestA"}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: %v; want %v", tc.name, got, want)
		}
	}
}
