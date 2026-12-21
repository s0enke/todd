package toy

import "testing"

// A "#toy:testing" line moved inside its function, here into a quoted
// string that bash then prints, changes the function's body: the same-code
// shortcut compares bodies, not layouts (roborev 2701).
func TestShapeTestingMarkerMovedInAFunctionChangesItsBody(t *testing.T) {
	before, err1 := Toy{}.Shape([]byte("seed() {\n#toy:testing\n\techo 'a\nb'\n}\n"))
	after, err2 := Toy{}.Shape([]byte("seed() {\n\techo 'a\n#toy:testing\nb'\n}\n"))

	if err1 != nil || err2 != nil || before.Funcs["seed"].Body == after.Funcs["seed"].Body {
		t.Errorf("seed body before %q (%v), after %q (%v): want them to differ", before.Funcs["seed"].Body, err1, after.Funcs["seed"].Body, err2)
	}
}
