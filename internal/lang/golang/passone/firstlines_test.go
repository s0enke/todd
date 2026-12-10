package main

import (
	"reflect"
	"testing"
)

// A short build output, below the cap, keeps all its lines and no empty one
// after its final newline (#1266, roborev 630).
func TestFirstLinesShort(t *testing.T) {
	got := firstLines("# example.com/calc\nsw_calc.go:3:2: undefined: x\n", 10)

	want := []string{"# example.com/calc", "sw_calc.go:3:2: undefined: x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
