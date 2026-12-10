package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeCheck switches a non-boolean expression site with its go/types closure
// type (#1105), so a mutant that breaks only there is checked and removed: 255
// to 256 overflows the uint8 the closure returns. A clean sibling at the same
// site stays.
func TestTypeCheckTypedExpression(t *testing.T) {
	orig := "package calc\n\nfunc F() uint8 {\n\tvar b uint8 = 255\n\treturn b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   strings.Replace(orig, "255", "256", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(orig, "255", "254", 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}})

	if problem != "" || !removed[1] || removed[2] {
		t.Errorf("removed = %v, problem %q; want mutant 1 only, which overflows the switched uint8", removed, problem)
	}
}
