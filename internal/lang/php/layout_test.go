//go:build php

package php

import "testing"

// A function's Layout is where its tokens sit relative to its first line:
// a line added or removed inside it changes Layout and not Body; a line
// above it, or a comment in place of a blank line, changes neither (#1648).
func TestShapeLayout(t *testing.T) {
	const pick = "<?php\nfunction pick(int $a, int $b): int\n{\n    if ($a > 0) {\n        return $a;\n    }\n\n    return $a + $b;\n}\n"
	for _, c := range []struct {
		name, src string
		moved     bool
	}{
		{"a comment line inside", "<?php\nfunction pick(int $a, int $b): int\n{\n    // first\n    if ($a > 0) {\n        return $a;\n    }\n\n    return $a + $b;\n}\n", true},
		{"a blank line removed inside", "<?php\nfunction pick(int $a, int $b): int\n{\n    if ($a > 0) {\n        return $a;\n    }\n    return $a + $b;\n}\n", true},
		{"a comment line above", "<?php\n// pick picks.\nfunction pick(int $a, int $b): int\n{\n    if ($a > 0) {\n        return $a;\n    }\n\n    return $a + $b;\n}\n", false},
		{"a comment in place of the blank line", "<?php\nfunction pick(int $a, int $b): int\n{\n    if ($a > 0) {\n        return $a;\n    }\n    // else\n    return $a + $b;\n}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			before, err := shaper(t).Shape([]byte(pick))
			if err != nil {
				t.Fatal(err)
			}
			after, err := shaper(t).Shape([]byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			b, a := before.Funcs["pick"], after.Funcs["pick"]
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
