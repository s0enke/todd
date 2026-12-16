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

// unlisted is toy whose listing cannot be built, as PHP's diff mode, which
// lists no diff mutants (roborev 773).
type unlisted struct{ toy.Toy }

func (unlisted) Listing() lang.Language { panic("no diff listing") }

// A package whose run selects tests runs them in pass one without asking
// for a listing: only an empty selection lists its mutants (#1236).
func TestPassOneSelectingTestsAsksNoListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	var left []lang.Mutant
	var problem string

	func() {
		defer func() {
			if r := recover(); r != nil {
				problem = "panic: " + r.(string)
			}
		}()
		left, problem = PassOne(targets, toy.Toy{}, running{Language: unlisted{}, t: unlisted{}, tests: []string{"test_add"}, limit: time.Second}, c, root, nil, func(lang.Mutant) bool { return true })
	}()

	if lines := lineNumbers(left); problem != "" || !slices.Equal(lines, nil) {
		t.Errorf("survivors on lines %v, problem %q; want none: test_add detects line 2", lines, problem)
	}
}
