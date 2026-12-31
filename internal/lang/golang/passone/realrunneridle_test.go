package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
)

// realRunner cuts a hanging run at the mutant's cut point (#1918), long before
// its wall limit, on each path a mutant runs on: the one build's binary and its
// own build. idleCut names a cut mutant once; a run that ended by itself is
// none.
func TestRealRunnerIdleCut(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":                        "module example.com/calc\n\ngo 1.24\n",
		"calc/calc.go":                  "package calc\n\nfunc Add(a, b int) int { return a + b }\n",
		"calc/calc_test.go":             "package calc\n\nimport (\n\t\"testing\"\n\t\"time\"\n)\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\ttime.Sleep(time.Minute)\n\t}\n}\n",
		".todd-passone/overlays/2.go":   "package calc\n\nfunc Add(a, b int) int { return a - b }\n",
		".todd-passone/overlays/2.json": `{"Replace":{"calc/calc.go":".todd-passone/overlays/2.go"}}`,
		".todd-passone/bin/onebuild":    "#!/bin/sh\n[ \"$TODD_MUTANT\" = 4 ] && exit 1\nsleep 60\n",
	})
	if err := os.Chmod(filepath.Join(root, ".todd-passone", "bin", "onebuild"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	rr := realRunner(root)
	if rr.idleCut == nil {
		t.Fatal("the real runner has no idleCut")
	}
	armed := func(n int) mutant {
		return mutant{N: n, LimitMs: 60000, CPULimitMs: 30000, idleCutMs: 500}
	}

	for _, c := range []struct {
		path    string
		n       int
		verdict string
		wantCut bool
	}{
		{"the one build", 1, rr.switched(armed(1), "calc"), true},
		{"its own build", 2, rr.mutant(armed(2), nil, "calc"), true},
		{"ended by itself", 4, rr.switched(armed(4), "calc"), false},
	} {
		want := map[bool]string{true: "timedout", false: "killed"}[c.wantCut]
		wall, _ := rr.used(c.n)
		if cut := rr.idleCut(c.n); c.verdict != want || cut != c.wantCut || wall > 30000 {
			t.Errorf("%s: %s, idleCut %v after %d ms; want %s, %v", c.path, c.verdict, cut, wall, want, c.wantCut)
		}
		if rr.idleCut(c.n) {
			t.Errorf("%s: asked again: idleCut, want none", c.path)
		}
	}
}
