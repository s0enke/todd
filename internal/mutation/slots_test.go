package mutation

import (
	"runtime"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Each mutant's run frees its slot: with one slot, the second of two
// mutants waits for the first, then is judged too.
func TestDetectedByFreesSlots(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	procs := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(procs) })
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tsub 5 3\n}\n",
	})
	add := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	sub := lang.Mutant{File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}

	left, by, problem := DetectedBy(base.MapsFor, base.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, map[string]string{"calc.toy": calc}, []lang.Mutant{add, sub})

	if problem != "" || !slices.Equal(left, []lang.Mutant{sub}) || len(by) != 1 {
		t.Errorf("survivors %v, detected by %v, problem %q; want sub, and add detected", left, by, problem)
	}
}
