package toy

import "testing"

// A function's layout is the line of each of its code lines, relative to
// its first (#1648): a comment line added inside it changes the layout and
// leaves Body as it was.
func TestShapeLayout(t *testing.T) {
	plain, err := Toy{}.Shape([]byte("add() {\n\techo $(($1 + $2))\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	moved, err := Toy{}.Shape([]byte(commented))
	if err != nil {
		t.Fatal(err)
	}

	p, m := plain.Funcs["add"], moved.Funcs["add"]
	if p.Layout != "0 1 2" || m.Layout != "0 2 3" || p.Body != m.Body {
		t.Errorf("layouts %q, %q (want \"0 1 2\", \"0 2 3\"); bodies %q, %q, want equal", p.Layout, m.Layout, p.Body, m.Body)
	}
}
