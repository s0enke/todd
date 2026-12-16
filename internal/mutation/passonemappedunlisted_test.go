package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// Through the detection map too, a package whose run selects tests runs
// them without asking for a listing, which a diff mode may not have
// (roborev 773).
func TestPassOneMappedSelectingTestsAsksNoListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute, Cache: t.TempDir()}
	c.Outcomes = &runner.OutcomeCache{Lang: toy.Toy{}, Root: root}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	var left []lang.Mutant
	var problem string

	func() {
		defer func() {
			if r := recover(); r != nil {
				problem = "panic: " + r.(string)
			}
		}()
		left, problem = PassOneMapped(targets, toy.Toy{}, running{Language: unlisted{}, t: unlisted{}, tests: []string{"test_add"}, limit: time.Second}, c, root, map[string]string{}, func(lang.Mutant) bool { return true })
	}()

	if lines := lineNumbers(left); problem != "" || !slices.Equal(lines, nil) {
		t.Errorf("survivors on lines %v, problem %q; want none: test_add detects line 2", lines, problem)
	}
}
