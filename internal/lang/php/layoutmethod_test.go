//go:build php

package php

import "testing"

// A method has a Layout too: a blank line moved inside it, with its span
// kept, changes it; a comment line above it does not (#1648, roborev 2254).
func TestShapeLayoutOfAMethod(t *testing.T) {
	const m = "<?php\nclass C\n{\n    public function m(int $a): int\n    {\n        if ($a > 0) {\n            return $a;\n        }\n\n        return 0;\n    }\n}\n"
	for _, c := range []struct {
		name, src string
		moved     bool
	}{
		{"a blank line moved inside", "<?php\nclass C\n{\n    public function m(int $a): int\n    {\n\n        if ($a > 0) {\n            return $a;\n        }\n        return 0;\n    }\n}\n", true},
		{"a comment line above", "<?php\nclass C\n{\n    // m picks.\n    public function m(int $a): int\n    {\n        if ($a > 0) {\n            return $a;\n        }\n\n        return 0;\n    }\n}\n", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			before, err := shaper(t).Shape([]byte(m))
			if err != nil {
				t.Fatal(err)
			}
			after, err := shaper(t).Shape([]byte(c.src))
			if err != nil {
				t.Fatal(err)
			}
			b, a := before.Funcs["C::m"], after.Funcs["C::m"]
			if b.Layout == "" {
				t.Fatal("no Layout")
			}
			if a.Body != b.Body {
				t.Errorf("Body changed")
			}
			if moved := a.Layout != b.Layout; moved != c.moved {
				t.Errorf("Layout moved = %v, want %v", moved, c.moved)
			}
		})
	}
}
