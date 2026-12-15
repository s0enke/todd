package main

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner vets the views of a one build that compiled (#1276): the
// literal 1 -> 2 mutant the closure hides from go test's vet falls back to
// its own build as a vet finding, and vetStats gives the two views vetted.
func TestRealRunnerOneBuildViewed(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Either(a int) bool { return a == 1 || a == 2 }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Either(a int) bool { return a == 2 || a == 2 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Either(a int) bool { return a == 0 || a == 2 }\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
	})
	t.Chdir(root)
	rr := realRunner(root)

	fell, out := rr.oneBuildOutput([]mutant{{N: 1, ID: "a"}, {N: 2, ID: "b"}}, "calc")
	views, ms := rr.vetStats()

	if len(fell) != 1 || fell[1] != "vet finding" || out != "" || views != 2 || ms <= 0 {
		t.Errorf("got fell %v, output %q, %d views in %d ms; want mutant 1 as a vet finding, a one build that compiled and two views timed", fell, out, views, ms)
	}
}
