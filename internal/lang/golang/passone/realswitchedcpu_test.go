package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner runs a switched mutant against the one build under its CPU
// limit (#1047): flipping >= to == makes the loop, which steps by two, miss
// 3 and spin, so the run ends at its 1 s CPU budget as cpulimit.
func TestRealRunnerSwitchedCPULimit(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":                  "package calc\n\nfunc Done(i int) bool { return i >= 3 }\n",
		"calc/calc_test.go":             "package calc\n\nimport \"testing\"\n\nfunc TestDone(t *testing.T) {\n\tfor i := 0; !Done(i); i += 2 {\n\t}\n}\n",
		".todd-passone/overlays/1.go":   "package calc\n\nfunc Done(i int) bool { return i == 3 }\n",
		".todd-passone/overlays/1.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/1.go"}}`,
	})
	if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	rr := realRunner(root)
	m := mutant{N: 1, ID: "a", LimitMs: 20000, CPULimitMs: 1000}
	if fell, out := rr.oneBuildOutput([]mutant{m}, "calc"); len(fell) != 0 || out != "" {
		t.Fatalf("one build: fell %v, output %q; want mutant 1 switched", fell, out)
	}

	if got, want := rr.switched(m, "calc"), "cpulimit"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
