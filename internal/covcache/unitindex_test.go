package covcache

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// The index answers what today's scans of the map's units answer, in the
// map's order, each unit once (#929): by line as Covering does (a failed
// unit covers every line; a block From..To; paths compared clean), and by
// name as CoveringTests' scan of the tests standing for a line does.
func TestUnitIndex(t *testing.T) {
	units := []lang.Unit{
		{Package: "a", Test: "TestA", Ran: []lang.Block{{File: "a.go", From: 1, To: 3}, {File: "a.go", From: 2, To: 2}, {File: "b.go", From: 5, To: 5}}},
		{Package: "a", Test: "TestB", Failed: true},
		{Package: "a", Test: "TestC", Ran: []lang.Block{{File: "./a.go", From: 3, To: 4}}},
		{Package: "b", Test: "TestA", Ran: []lang.Block{{File: "b.go", From: 5, To: 6}}},
	}
	x := covermap.IndexOf(units)

	for _, file := range []string{"a.go", "./a.go", "b.go", "c.go"} {
		for n := range 8 {
			if got, want := x.Covering(file, n), covermap.Covering(units, lang.Mutant{File: file, Line: n}); !reflect.DeepEqual(got, want) {
				t.Errorf("covering(%s, %d) = %v, want %v", file, n, got, want)
			}
		}
	}
	scan := func(tests []lang.Unit) []lang.Unit { // CoveringTests' scan before the index
		var out []lang.Unit
		for _, u := range units {
			if slices.ContainsFunc(tests, func(n lang.Unit) bool { return n.Package == u.Package && n.Test == u.Test }) {
				out = append(out, u)
			}
		}
		return out
	}
	for _, tests := range [][]lang.Unit{
		nil,
		{{Package: "a", Test: "TestA"}},
		{{Package: "a", Test: "TestA"}, {Package: "a", Test: "TestA"}},
		{{Package: "b", Test: "TestA"}},
		{{Package: "a", Test: "TestC"}, {Package: "a", Test: "TestA"}},
		{{Package: "x", Test: "TestNone"}},
	} {
		t.Run(fmt.Sprint(tests), func(t *testing.T) {
			if got, want := x.Called(tests), scan(tests); !reflect.DeepEqual(got, want) {
				t.Errorf("called = %v, want %v", got, want)
			}
		})
	}
}
