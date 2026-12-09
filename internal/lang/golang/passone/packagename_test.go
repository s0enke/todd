package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// typeCheck names the toddMutant file's package by the package clause, not
// the directory: in calcdir (package calc) the broken mutant is removed and
// the clean one stays.
func TestTypeCheckPackageName(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	broken := "package calc\n\nfunc F() int {\n\tc := 0\n\tnope()\n\treturn c\n}\n"
	clean := "package calc\n\nfunc F() int {\n\tc := 0\n\tc--\n\treturn c\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/m\n\ngo 1.25\n",
		"calcdir/calc.go":               orig,
		".todd-passone/overlays/1.go":   broken,
		".todd-passone/overlays/1.json": `{"Replace":{"calcdir/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   clean,
		".todd-passone/overlays/2.json": `{"Replace":{"calcdir/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)

	removed, problem := typeCheck(root, "calcdir", []mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}})

	if !removed[1] || removed[2] || problem != "" {
		t.Errorf("removed = %v, problem %q; want the broken mutant 1 only", removed, problem)
	}
}
