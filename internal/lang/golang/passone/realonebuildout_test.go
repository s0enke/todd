package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner wires the one build through oneBuildOut (#1266): a switched
// package that does not compile returns the compiler's output, which run
// reports on a whole fallback.
func TestRealRunnerOneBuildOutput(t *testing.T) {
	orig := "package calc\n\nfunc F() int {\n\tc := 0\n\tc++\n\treturn c\n}\n"
	broken := "package calc\n\nfunc F() int {\n\tc := 0\n\tnope()\n\treturn c\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   broken,
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(root)

	ob := realRunner(root).oneBuildOutput
	if ob == nil {
		t.Fatal("realRunner did not wire oneBuildOutput; want it set to oneBuildOut")
	}
	if fell, out := ob([]mutant{{N: 1, ID: "a"}}, "calc"); len(fell) != 0 || out == "" {
		t.Errorf("got fell %v, output %q; want mutant 1 switched and the failed build's output", fell, out)
	}
}
