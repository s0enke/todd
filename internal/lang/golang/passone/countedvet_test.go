package main

import (
	"reflect"
	"testing"
)

// countedVet gives vet's lines and counts its findings by analyzer across
// the runs (#1276), so the pass 1 stats line shows which analyzers drive
// the vet fallbacks.
func TestCountedVet(t *testing.T) {
	by := map[string]int{}
	vet := countedVet(func(overlay string) map[string][]vetFinding {
		return map[string][]vetFinding{overlay: {{3, "bools"}, {5, "composites"}}}
	}, by)

	vet("a")
	got := vet("b")

	if want := map[string][]int{"b": {3, 5}}; !reflect.DeepEqual(got, want) {
		t.Errorf("lines = %v, want %v", got, want)
	}
	if want := map[string]int{"bools": 2, "composites": 2}; !reflect.DeepEqual(by, want) {
		t.Errorf("by analyzer = %v, want %v", by, want)
	}
}
