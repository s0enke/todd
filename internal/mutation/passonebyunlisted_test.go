package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// unlistedBy is toy whose listing cannot be built, as PHP's diff mode,
// which lists no diff mutants (roborev 773).
type unlistedBy struct{ toy.Toy }

func (unlistedBy) Listing() lang.Language { panic("no diff listing") }

// TestPassOneSelectingTestsAsksNoListing through PassOneBy (#1362): a
// package whose choice runs tests runs them without asking for a listing;
// only a choice of none lists its mutants (#1236).
func TestPassOneByChosenTestsAskNoListing(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	c := runner.Config{MutationTimeout: time.Minute, TestTimeout: time.Minute}
	targets := map[string]cycle.Target{".": {Funcs: []string{"add"}}}
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}, Units: []lang.Unit{
		{Package: ".", Test: "test_add", Elapsed: time.Second, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}},
	}}
	s := BoundSelection(testruntest.MapOf(cov), unlistedBy{}, c, root, nil, SelectionFacts{})
	var left []lang.Mutant
	var problem string

	func() {
		defer func() {
			if r := recover(); r != nil {
				problem = "panic: " + r.(string)
			}
		}()
		left, problem = PassOneBy(runwire.Broker, git.Adapter{}, targets, toy.Toy{}, s, c, root, nil, func(lang.Mutant) bool {
			return true
		})
	}()

	if lines := lineNumbers(left); problem != "" || !slices.Equal(lines, nil) {
		t.Errorf("survivors on lines %v, problem %q; want none: test_add detects line 2", lines, problem)
	}
}
