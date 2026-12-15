package main

import (
	"reflect"
	"testing"
)

// viewFell is the mutants a view's vet findings fall back (#1276): the one
// whose arm holds a finding's line, and every mutant of the view for a line
// in no arm, as two mutants in place together can give a finding neither
// gives alone.
func TestViewFell(t *testing.T) {
	v := view{arms: map[int][2]int{1: {4, 4}, 3: {6, 8}}}
	for _, tc := range []struct {
		name  string
		lines []int
		want  map[int]bool
	}{
		{"first arm", []int{4}, map[int]bool{1: true}},
		{"second arm's first line", []int{6}, map[int]bool{3: true}},
		{"second arm's last line", []int{8}, map[int]bool{3: true}},
		{"no arm", []int{5}, map[int]bool{1: true, 3: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := viewFell(v, tc.lines); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
