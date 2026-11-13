package check

import (
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// An edit that only adds tests runs them alone on the mutants of the code
// they ran, and the old tests only on what they detect (#445): the weak
// TestDouble, which runs Double too, never shares a run with the added
// TestTwice. The kills stay Q58's.
func TestAddedKillsRunsAddedTestsAlone(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := "package calc\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\t_ = Double(2)\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Double(a int) int {\n\treturn a * 2\n}\n",
		"calc_test.go": old,
	})
	var runs [][]lang.Unit
	l := fixture.Recorded{Mu: &sync.Mutex{}, Runs: &runs}

	kills, problem := addedKills(l, runner.LoadConfig(), root, "calc_test.go", old+"\nfunc TestTwice(t *testing.T) {\n\tif Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n")

	if problem != "" || len(kills) == 0 {
		t.Fatalf("kills %v, problem %q; want TestTwice's kills", kills, problem)
	}
	for _, units := range runs {
		if len(units) > 1 {
			t.Errorf("a run of %v: want the added test alone, the old one only on what it detects", units)
		}
	}
}

// A coverage map that fails is a problem, never a verdict without kills:
// here the project has no go.mod.
func TestAddedKillsCoverageMapFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})

	kills, problem := addedKills(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestNew(t *testing.T) {}\n")

	if problem == "" {
		t.Errorf("kills %v; want a problem: no coverage map without go.mod", kills)
	}
}
