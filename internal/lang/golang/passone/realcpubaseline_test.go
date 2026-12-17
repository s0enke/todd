package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realCPUBaseline builds the package's test binary unmutated and reads the
// CPU time of one run of all its tests (#1047), under the plan's longest
// wall limit. A test that fails, one past that limit, and a package that
// does not build give no measure.
func TestRealCPUBaseline(t *testing.T) {
	busy := "package calc\n\nimport \"testing\"\n\nfunc TestBusy(t *testing.T) {\n\ts := 0\n\tfor i := 0; i < 300000000; i++ {\n\t\ts += i\n\t}\n\t_ = s\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":            "module example.com/calc\n\ngo 1.25\n",
		"calc/calc.go":      "package calc\n",
		"calc/calc_test.go": busy,
		"red/red.go":        "package red\n",
		"red/red_test.go":   "package red\n\nimport \"testing\"\n\nfunc TestRed(t *testing.T) { t.Fatal(\"red\") }\n",
		"slow/slow.go":      "package slow\n",
		"slow/slow_test.go": "package slow\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestSlow(t *testing.T) { time.Sleep(5 * time.Second) }\n",
		"bad/bad.go":        "package bad\n\nfunc F() { nope() }\n",
	})
	if err := os.MkdirAll(filepath.Join(root, ".todd-passone", "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	plan := []mutant{{N: 1, LimitMs: 500}, {N: 2, LimitMs: 3000}}

	if ms, ok := realCPUBaseline(root, plan, "calc"); !ok || ms <= 0 {
		t.Errorf("calc: got %d ms, ok %v; want above zero, ok", ms, ok)
	}
	// bad right after calc: its failed build must not run calc's binary.
	for _, pkg := range []string{"bad", "red", "slow"} {
		if _, ok := realCPUBaseline(root, plan, pkg); ok {
			t.Errorf("%s: got a measure, want none", pkg)
		}
	}
}
