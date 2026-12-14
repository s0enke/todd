package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner vets a failed one build (#1272): the || -> && mutant go test's
// vet rejects falls back to its own build as a vet finding, and the one
// build compiles without it, so the package does not fall back whole.
func TestRealRunnerOneBuildVetted(t *testing.T) {
	orig := "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  orig,
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Either(a int) bool { return a == 1 && a == 2 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	t.Chdir(root)

	fell, out := realRunner(root).oneBuildOutput([]mutant{{N: 1, ID: "a"}}, "calc")

	if len(fell) != 1 || fell[1] != "vet finding" || out != "" {
		t.Errorf("got fell %v, output %q; want mutant 1 as a vet finding and a one build that compiled", fell, out)
	}
}
