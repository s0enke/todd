package main

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeCheck also removes a mutant of an empty if's comparison (#1294): pass
// 1 plans no mutant no test can detect. The same mutant of an if with a body
// stays.
func TestTypeCheckRemovesEmptyIfCondition(t *testing.T) {
	orig := "package calc\n\nfunc F(x string) {\n\tif x != \"\" {\n\t}\n}\n\nfunc G(y string) int {\n\tif y != \"\" {\n\t\treturn 1\n\t}\n\treturn 0\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/m\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   strings.Replace(orig, "x != ", "x == ", 1),
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   strings.Replace(orig, "y != ", "y == ", 1),
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "calc", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}})

	if !removed[1] || removed[2] || problem != "" {
		t.Errorf("removed = %v, problem %q; want the empty if's mutant 1 only", removed, problem)
	}
}
