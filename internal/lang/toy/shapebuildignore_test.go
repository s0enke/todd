package toy

import "testing"

// "#toy:build ignore" on the first line is a comment toy acts on (#1410),
// as Go's Shape keeps a build constraint: adding it changes the skeleton,
// so the edit is no code-unchanged one.
func TestShapeKeepsTheBuildIgnoreLine(t *testing.T) {
	src := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

	was, err1 := Toy{}.Shape([]byte(src))
	is, err2 := Toy{}.Shape([]byte("#toy:build ignore\n" + src))

	if err1 != nil || err2 != nil || was.Skeleton == is.Skeleton {
		t.Errorf("skeletons %q and %q (%v, %v), want them to differ", was.Skeleton, is.Skeleton, err1, err2)
	}
}
