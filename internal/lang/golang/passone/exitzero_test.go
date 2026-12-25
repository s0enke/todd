package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// A mutant that makes a test reach os.Exit(0) is detected (#1895), on its own
// build and in the one build, as under `go test` and in the mutation wrapper.
func TestRealRunnerMutantThatExitsWithZero(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nimport \"os\"\n\nfunc Stop(i int) {\n\tif i > 3 {\n\t\tos.Exit(0)\n\t}\n}\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestStop(t *testing.T) { Stop(1) }\n",
		".todd-passone/overlays/1.go":   "package calc\n\nimport \"os\"\n\nfunc Stop(i int) {\n\tif i < 3 {\n\t\tos.Exit(0)\n\t}\n}\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	rr := realRunner(root)
	m := mutant{N: 1, ID: "a", LimitMs: 60000}
	if fell, out := rr.oneBuildOutput([]mutant{m}, "calc"); len(fell) != 0 || out != "" {
		t.Fatalf("one build: fell %v, output %q; want mutant 1 switched", fell, out)
	}

	own, switched := rr.mutant(m, nil, "calc"), rr.switched(m, "calc")

	if own != "killed" || switched != "killed" {
		t.Errorf("own build %s, one build %s; want killed in both", own, switched)
	}
}
