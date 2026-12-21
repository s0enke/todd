package mutation

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// TestPassOneMappedSelectingNoTestRunsNone through PassOneMappedBy
// (#1362): through the detection map too, a package where no unit passes
// runs no test, and its mutants survive (#1236).
func TestPassOneMappedByPassingNoneRunsNone(t *testing.T) {
	ran := filepath.Join(t.TempDir(), "ran")
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\techo x >> " + ran + "\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	l := ided{}
	c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	s := NewSelection(l, c, root, SelectionFacts{Passing: []lang.UnitID{}})

	left, problem := PassOneMappedBy(base.Kept, git.Adapter{}, targets, l, s, c, root, map[string]string{}, func(lang.Mutant) bool { return true })

	_, err := os.Stat(ran)
	if lines := lineNumbers(left); problem != "" || !os.IsNotExist(err) || !slices.Equal(lines, []int{2}) {
		t.Errorf("survivors on lines %v, problem %q, a test ran: %v; want line 2 and no test run", lines, problem, err == nil)
	}
}
