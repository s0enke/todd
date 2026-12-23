package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner's used is the wall and CPU ms of one mutant's test runs since it
// was last asked (#1499), on each path a mutant runs on: the one build's
// binary, its own build (the build's time is not in it) and the copy of the
// tree. A sleep takes wall time and almost no CPU time, a spin both.
func TestRealRunnerUsed(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":             "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\ttime.Sleep(300 * time.Millisecond)\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(Add(1, 2))\n\t}\n}\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/bin/onebuild":    "#!/bin/sh\nsleep 0.3\nexit 1\n",
		".todd-passone/tree.test":       "#!/bin/sh\nwhile :; do :; done\n",
		".todd-passone/tree/calc/x":     "",
	})
	for _, bin := range []string{"bin/onebuild", "tree.test"} {
		if err := os.Chmod(filepath.Join(root, ".todd-passone", bin), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(root)
	rr := realRunner(root)

	rr.switched(mutant{N: 1, LimitMs: 60000}, "calc")
	rr.switched(mutant{N: 1, LimitMs: 60000}, "calc")
	own := rr.mutant(mutant{N: 2, LimitMs: 60000}, nil, "calc")
	child := rr.child(mutant{N: 3, LimitMs: 60000, CPULimitMs: 2000, ChildRuns: []string{"^(TestX)$"}}, "calc")

	if wall, cpu := rr.used(1); wall < 600 || cpu >= wall/2 {
		t.Errorf("two switched sleeps of 300 ms: %d ms, CPU %d ms", wall, cpu)
	}
	buildMs, _ := rr.split()
	if wall, cpu := rr.used(2); own != "killed" || wall < 300 || wall >= buildMs+300 || cpu >= wall {
		t.Errorf("an own build's run, %s, with a sleep of 300 ms: %d ms, CPU %d ms, build %d ms", own, wall, cpu, buildMs)
	}
	if wall, cpu := rr.used(3); child != "cpulimit" || wall < 1000 || cpu < 1000 {
		t.Errorf("a child test's spin of 2 s, %s: %d ms, CPU %d ms", child, wall, cpu)
	}
	if wall, cpu := rr.used(1); wall != 0 || cpu != 0 {
		t.Errorf("asked again: %d ms, CPU %d ms; want none", wall, cpu)
	}
}
