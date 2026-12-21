package toy

import "testing"

// "#toy:testing" is a comment toy's dependency listing acts on (#1684), as
// Go's Shape keeps an import of testing: adding it changes the skeleton, so
// the edit that makes a file a testing helper is no code-unchanged one
// (roborev 2674).
func TestShapeKeepsTheTestingMarker(t *testing.T) {
	src := ". ./calc.toy\nfake_add() {\n\techo 5\n}\n"

	was, err1 := Toy{}.Shape([]byte(src))
	is, err2 := Toy{}.Shape([]byte(src + "#toy:testing\n"))

	if err1 != nil || err2 != nil || was.Skeleton == is.Skeleton {
		t.Errorf("skeletons %q and %q (%v, %v), want them to differ", was.Skeleton, is.Skeleton, err1, err2)
	}
}
