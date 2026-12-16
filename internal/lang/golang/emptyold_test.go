package golang

import "testing"

// A new test file is an edit from an empty file (#1196): its tests are
// added, nothing else changes, and it reads without an error.
func TestTestFileEditFromAnEmptyFile(t *testing.T) {
	const new = `package calc

import "testing"

func TestA(t *testing.T) {}

func TestB(t *testing.T) {}
`
	e, err := Go{}.TestFileEdit(nil, []byte(new))
	if err != nil || e.Other {
		t.Errorf("got %+v, %v; want no error and Other false", e, err)
	}
}
