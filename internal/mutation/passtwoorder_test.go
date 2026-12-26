package mutation

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Pass two states its mutants in (file, line, id) order, whatever order pass
// one's survivors come in (#1889): the "pass 2 mutant" lines, which the allow
// hint lists, and the survivors. Pass one collects them from a set, so each
// run of a check gives another order.
func TestPassTwoStatesItsMutantsInOneOrder(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_calc() {\n\tadd 2 3\n\tsub 5 3\n}\n",
	})
	cov := lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_calc", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 6}}}},
		Packages: map[string]string{".": "."},
	}
	add := lang.Mutant{ID: "m9", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	subA := lang.Mutant{ID: "m1", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}
	subB := lang.Mutant{ID: "m2", File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+true\n"}
	want := []lang.Mutant{add, subA, subB}

	for _, survivors := range [][]lang.Mutant{{add, subA, subB}, {subB, subA, add}, {subA, add, subB}} {
		c := runner.LoadConfig()
		c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

		left, _, problem := DetectedIn(git.Adapter{}, toy.Toy{}, c, root, map[string]string{}, survivors, cov)

		var logged []string
		for _, m := range metricsNamed(t, c.Metrics, "pass 2 mutant") {
			logged = append(logged, m["id"].(string))
		}
		if problem != "" || !slices.Equal(logged, []string{"m9", "m1", "m2"}) || !slices.Equal(left, want) {
			t.Errorf("survivors %v: problem %q, lines %v, left %v; want lines m9, m1, m2 and left in that order", survivors, problem, logged, left)
		}
	}
}
