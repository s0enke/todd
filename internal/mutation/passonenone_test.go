package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A dir whose mutation run selects no test runs no test in pass one, and
// its mutants survive it (#1236): no passing test of the dir can detect
// them. Toy reads an empty selection as all tests, which detect it here.
func TestPassOneSelectingNoTestRunsNone(t *testing.T) {
	ran := filepath.Join(t.TempDir(), "ran")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\techo x >> " + ran + "\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}

	left, problem := PassOne(targets, toy.Toy{}, running{Language: toy.Toy{}, t: toy.Toy{}, limit: time.Second}, c, root, nil, func(lang.Mutant) bool { return true })

	_, err := os.Stat(ran)
	if lines := lineNumbers(left); problem != "" || !os.IsNotExist(err) || !slices.Equal(lines, []int{2}) {
		t.Errorf("survivors on lines %v, problem %q, a test ran: %v; want line 2 and no test run", lines, problem, err == nil)
	}
}

// lineNumbers are the mutants' lines, sorted.
func lineNumbers(ms []lang.Mutant) []int {
	var out []int
	for _, m := range ms {
		out = append(out, m.Line)
	}
	slices.Sort(out)
	return out
}
