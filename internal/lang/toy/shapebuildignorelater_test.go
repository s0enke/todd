package toy

import "testing"

// "#toy:build ignore" below the first line is a plain comment (#1410), as
// the runner reads only the first line: no code.
func TestShapeDropsALaterBuildIgnoreLine(t *testing.T) {
	src := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"

	was, err1 := Toy{}.Shape([]byte(src))
	is, err2 := Toy{}.Shape([]byte("# calc\n#toy:build ignore\n" + src))

	if err1 != nil || err2 != nil || was.Skeleton != is.Skeleton {
		t.Errorf("skeletons %q and %q (%v, %v), want them equal", was.Skeleton, is.Skeleton, err1, err2)
	}
}
