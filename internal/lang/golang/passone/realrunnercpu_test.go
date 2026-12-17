package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner runs a mutant on its own build under its CPU limit (#1047): a
// mutant that makes the test spin ends at its 1 s CPU budget, well inside its
// wall limit, as cpulimit.
func TestRealRunnerMutantCPULimit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Next(i int) int { return i + 1 }\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestNext(t *testing.T) {\n\tfor i := 0; i != 3; i = Next(i) {\n\t}\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Next(i int) int { return i - 1 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	got := realRunner(root).mutant(mutant{N: 1, ID: "a", LimitMs: 20000, CPULimitMs: 1000}, nil, "calc")

	if want := "cpulimit"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
