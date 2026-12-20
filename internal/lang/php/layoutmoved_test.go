//go:build php

package php

import "testing"

// Layout changes when a token changes line, also where each line keeps its
// count of tokens (#1648, roborev 2251).
func TestShapeLayoutMovedTokens(t *testing.T) {
	before, err := shaper(t).Shape([]byte("<?php\nfunction f()\n{\n    g(1,);\n    h(2);\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	after, err := shaper(t).Shape([]byte("<?php\nfunction f()\n{\n    g(1); h\n    (2,);\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	b, a := before.Funcs["f"], after.Funcs["f"]
	if a.Body != b.Body {
		t.Errorf("Body changed")
	}
	if a.Layout == b.Layout {
		t.Errorf("Layout kept")
	}
}
