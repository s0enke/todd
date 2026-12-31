package mutation

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// plainSelection is the selection of m's runs with no facts: a language
// that runs only all its tests runs its own run (#1362).
func plainSelection(m lang.Language, c runner.Config, root string) Selection {
	return BoundSelection(testruntest.MapOf(lang.CoverageMap{}), m, c, root, nil, SelectionFacts{})
}

// TestSetTimedOut through SetBy (#1362): a mutation run cut off at its
// limit is a problem that names the limit as a Go duration (#523).
func TestSetByTimedOut(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{"src/Calc.php": "<?php\n"})
	c := runner.Config{MutationTimeout: 4 * time.Minute}
	c.After = func(time.Duration) <-chan time.Time { return time.After(0) } // the 4 m are over at once

	_, problem := SetBy(runwire.Broker, git.Adapter{}, fixture.Vendoring{}, plainSelection(sleeping{}, c, root), c, nil, root, "src", nil, nil)

	if want := "the mutation run took longer than TODD_MUTATION_TIMEOUT (4m0s)"; problem != want {
		t.Errorf("got %q, want %q", problem, want)
	}
}

// TestSetLeavesOutVendorOfRealAdapter through SetBy (#1362): the run's
// shadow copy leaves out the vendor folder of l, the real adapter (#477).
func TestSetByLeavesOutVendorOfRealAdapter(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"vendor/autoload.php": "<?php\n",
		"src/Calc.php":        "<?php\n",
	})
	var listed []string
	parse := func(b []byte) ([]lang.Mutant, error) {
		listed = strings.Fields(string(b))
		return nil, nil
	}
	c := runner.Config{MutationTimeout: 60 * time.Second}

	_, problem := SetBy(runwire.Broker, git.Adapter{}, fixture.Vendoring{}, plainSelection(listingFiles{}, c, root), c, parse, root, "src", nil, nil)

	if problem != "" || !slices.Contains(listed, "src") || slices.Contains(listed, "vendor") {
		t.Errorf("shadow copy %q, problem %q; want src without vendor", listed, problem)
	}
}

// TestMutationGetsFuncsSorted through SetBy (#1362): the mutation tool gets
// the functions sorted (#347); nil still means the whole package.
func TestSetByGivesFuncsSorted(t *testing.T) {
	for _, tc := range []struct{ funcs, want []string }{
		{[]string{"zed", "alpha", "mid"}, []string{"alpha", "mid", "zed"}},
		{nil, nil},
	} {
		var got []string
		root := t.TempDir()
		// No TODD_MUTATION_TIMEOUT: the call is made, the tool never runs.
		SetBy(runwire.Broker, git.Adapter{}, toy.Toy{}, plainSelection(recording{toy.Toy{}, &got}, runner.Config{}, root), runner.Config{}, nil, root, ".", nil, tc.funcs)
		if !slices.Equal(got, tc.want) || (got == nil) != (tc.want == nil) {
			t.Errorf("%q: the mutation call got %q, want %q", tc.funcs, got, tc.want)
		}
	}
}

// TestMutationReportStored through SetBy (#1362): a mutation-tool call's
// report is stored (#350), and the next check takes it without a run.
func TestSetByReportStored(t *testing.T) {
	t.Parallel()
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l, c := fingerprinted{}, runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.Cache = 60*time.Second, 60*time.Second, t.TempDir()
	set := func() (map[lang.Mutant]bool, string) { // a new check's mutation-tool call
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		return SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(l, c, root), c, l.ParseMutation, root, ".", nil, []string{"add"})
	}
	first, problem := set()
	if problem != "" || len(first) == 0 {
		t.Fatalf("first check: %d mutants, problem %q; want test_add's kills", len(first), problem)
	}
	c.MutationTimeout = 0 // the tool would be killed at once

	second, problem := set()

	if problem != "" || len(second) != len(first) {
		t.Errorf("second check: %d mutants, problem %q; want the first's %d from its stored report", len(second), problem, len(first))
	}
}
