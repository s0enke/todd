package refactor

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A removal that deletes every test of package a while b's tests still
// pass and ran a's code is no #1028 deny (#1362, roborev 912): a unit
// passes after it, so the mutants go on to the last green, which here
// detects none of them, and the removal is allowed.
func TestLostSinceOfOtherPackagesPassingIsNoNoneDeny(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	const calc = "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"a/calc.toy":      calc,
		"b/calc_test.toy": ". ../a/calc.toy\ntest_b() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	})
	cov := lang.CoverageMap{Packages: map[string]string{"a": "a", "b": "b"}, Units: []lang.Unit{
		{Package: "a", Test: "test_a", Elapsed: time.Second, Ran: []lang.Block{{File: "a/calc.toy", From: 2, To: 2}}},
		{Package: "b", Test: "test_b", Elapsed: time.Second, Ran: []lang.Block{{File: "a/calc.toy", From: 2, To: 2}}},
	}}
	c := headConfig()
	s := mutation.BoundSelection(testruntest.MapOf(cov), toy.Toy{}, c, root, nil, mutation.SelectionFacts{Passing: []lang.UnitID{{"b", "test_b"}}})
	was := func(map[string]string, []lang.Mutant, func(lang.Unit) bool) (map[lang.Mutant]bool, string) {
		return map[lang.Mutant]bool{}, ""
	}

	got := judge.OfLost(lostSinceIn(runwire.Broker, git.Adapter{}, toy.Toy{}, selectionRun{s: s, vcs: git.Adapter{}, broker: runwire.Broker}, c, root, map[string]string{}, "a", nil, cov, was, func(_ map[string]string, l []lang.Mutant, _ func(lang.Unit) bool) ([]lang.Mutant, string) {
		return l, ""
	}))

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow: b's test_b passes, and the last green detects no mutant", got)
	}
}
