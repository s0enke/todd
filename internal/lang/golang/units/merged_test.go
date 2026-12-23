package main

import (
	"slices"
	"testing"
)

// A block both the test and its child process ran is the child's, one time
// (#1740).
func TestMerged(t *testing.T) {
	a, b, c := block{File: "a.go", From: 1, To: 2}, block{File: "b.go", From: 1, To: 2}, block{File: "c.go", From: 1, To: 2}
	childB, childC := b, c
	childB.Child, childC.Child = true, true

	got := merged([]block{a, b}, []block{b, c})

	if want := []block{a, childB, childC}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
