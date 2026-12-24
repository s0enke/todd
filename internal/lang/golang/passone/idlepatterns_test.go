package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// Each -run pattern's run is armed by itself (#1918): the first pattern's run
// passes, the second one's hangs and is cut at the mutant's cut point.
func TestRealRunnerIdleCutSecondPattern(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                     "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":               "package calc\n",
		".todd-passone/bin/onebuild": "#!/bin/sh\n[ \"$1\" = '-test.run=^(TestA)$' ] && exit 0\nsleep 60\n",
	})
	if err := os.Chmod(filepath.Join(root, ".todd-passone", "bin/onebuild"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	rr := realRunner(root)
	m := mutant{N: 1, LimitMs: 60000, CPULimitMs: 30000, idleCutMs: 500, Runs: []string{"^(TestA)$", "^(TestB)$"}}
	v := rr.switched(m, "calc")
	wall, _ := rr.used(1)
	if cut := rr.idleCut(1); v != "timedout" || !cut || wall > 30000 {
		t.Errorf("%s, idleCut %v after %d ms; want timedout, true", v, cut, wall)
	}
}
