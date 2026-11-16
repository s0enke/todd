package toy

import "testing"

// A function with no closing line does not parse.
func TestUnclosedFunctionDoesNotParse(t *testing.T) {
	src := []byte("add() {\n\techo $(($1 +\n")
	_, serr := Toy{}.Shape(src)
	_, terr := Toy{}.Tests(src)
	_, nerr := Toy{}.NonTests(src)
	if serr == nil || terr == nil || nerr == nil {
		t.Errorf("errors %v, %v, %v; want one from each", serr, terr, nerr)
	}
}
