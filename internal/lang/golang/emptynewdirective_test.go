package golang

import "testing"

// A deleted test file's free directive is no free comment that goes with
// it: a //line directive remaps positions, a +build line constrains the
// build, so each is other (roborev 1591, #1538).
func TestTestFileEditDeletedFileDirective(t *testing.T) {
	const rest = "package calc\n\nimport \"testing\"\n\nfunc TestSub(t *testing.T) {}\n"
	for _, head := range []string{"//line generated.go:100\n", "// +build linux\n\n"} {
		e, err := Go{}.TestFileEdit([]byte(head+rest), nil)
		if err != nil || !e.Other {
			t.Errorf("%q: got other %v (%v), want other", head, e.Other, err)
		}
	}
}
