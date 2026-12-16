package golang

import (
	"maps"
	"slices"
	"testing"
)

// A deleted test file is an edit to an empty file (#1196): its helpers'
// lines and its consts are removed, and it reads without an error.
func TestTestFileEditToAnEmptyFile(t *testing.T) {
	const old = `package calc

import "testing"

const unit = 1

func helper() int {
	return unit
}

func TestA(t *testing.T) { _ = helper() }
`
	e, err := Go{}.TestFileEdit([]byte(old), nil)
	if err != nil || e.Other || !slices.Equal(slices.Sorted(maps.Keys(e.Helpers)), []int{7, 8, 9}) || !slices.Equal(e.Decls, []string{"unit"}) {
		t.Errorf("got %+v, %v; want helper lines 7-9, decl unit, no error and Other false", e, err)
	}
}
