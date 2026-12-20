package golang

import "testing"

// Layout changes when a token changes line, also where a //line directive
// renames the lines and where each line keeps its count of tokens (#1648,
// roborev 2251).
func TestShapeLayoutMovedTokens(t *testing.T) {
	for _, c := range []struct{ name, before, after string }{
		{"a blank line above a //line directive",
			"package p\n\nfunc F(c bool) int {\n\tif c {\n\t\treturn 1\n\t}\n//line gen.go:100\n\treturn 2\n}\n",
			"package p\n\nfunc F(c bool) int {\n\tif c {\n\t\treturn 1\n\t}\n\n//line gen.go:100\n\treturn 2\n}\n"},
		{"each line keeps its count of tokens",
			"package p\n\nfunc F(c bool) {\n\tif c {\n\t\tg(h(1,),)\n\t\treturn\n\t}\n\tk(m(1))\n}\n",
			"package p\n\nfunc F(c bool) {\n\tif c {\n\t\tg(h(1)); return\n\t}\n\tk(\n\t\tm(1,),)\n}\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			before, err := Go{}.Shape([]byte(c.before))
			if err != nil {
				t.Fatal(err)
			}
			after, err := Go{}.Shape([]byte(c.after))
			if err != nil {
				t.Fatal(err)
			}
			b, a := before.Funcs["F"], after.Funcs["F"]
			if a.Body != b.Body {
				t.Errorf("Body changed")
			}
			if a.Layout == b.Layout {
				t.Errorf("Layout kept")
			}
		})
	}
}
