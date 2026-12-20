package golang

import "testing"

// A function's Layout is where its tokens sit relative to its first line:
// a line added or removed inside it changes Layout and not Body; a line
// above it, or a comment in place of a blank line, changes neither (#1648).
func TestShapeLayout(t *testing.T) {
	const pick = "package calc\n\nfunc Pick(a, b int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\n\treturn a + b\n}\n"
	for _, c := range []struct {
		name, src string
		moved     bool
	}{
		{"a comment line inside", "package calc\n\nfunc Pick(a, b int) int {\n\t// first\n\tif a > 0 {\n\t\treturn a\n\t}\n\n\treturn a + b\n}\n", true},
		{"a blank line removed inside", "package calc\n\nfunc Pick(a, b int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\treturn a + b\n}\n", true},
		{"a comment line above", "package calc\n\n// Pick picks.\nfunc Pick(a, b int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\n\treturn a + b\n}\n", false},
		{"a comment in place of the blank line", "package calc\n\nfunc Pick(a, b int) int {\n\tif a > 0 {\n\t\treturn a\n\t}\n\t// else\n\treturn a + b\n}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			before, err := Go{}.Shape([]byte(pick))
			if err != nil {
				t.Fatal(err)
			}
			after, err := Go{}.Shape([]byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			b, a := before.Funcs["Pick"], after.Funcs["Pick"]
			if a.Body != b.Body {
				t.Errorf("Body changed")
			}
			if b.Layout == "" {
				t.Fatal("no Layout")
			}
			if moved := a.Layout != b.Layout; moved != c.moved {
				t.Errorf("Layout moved = %v, want %v", moved, c.moved)
			}
		})
	}
}
