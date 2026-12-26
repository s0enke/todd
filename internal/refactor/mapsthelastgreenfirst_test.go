package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
)

// With a last green's map of another environment only, a test edit at a
// cycle's end maps the last green first (#1868): a helper changed since then
// is judged on what its tests ran there.
func TestUnchangedSinceMapsTheLastGreenInTheChecksEnvironment(t *testing.T) {
	root := helperElsewhere(t)

	got := unchangedSince(git.Adapter{}, fingerprinted{}, headConfig(), root, "helper_test.toy", "check() {\n\t:\n}\n")

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:") {
		t.Errorf("got %+v, want test-weakened naming calc.toy", got)
	}
}

// A test file new since the last green whose top-level code reaches the old
// tests, as a TestMain does, is judged too: they check nothing with it
// (#1868).
func TestUnchangedSinceMapsTheLastGreenForANewFile(t *testing.T) {
	const tests = ". ./calc.toy\nLIMIT=\nfor f in limit*_test.toy; do . \"./$f\"; done\ntest_add() {\n\t[ -n \"$LIMIT\" ] || [ \"$(add 2 3)\" = 5 ]\n}\n"
	root := mapElsewhere(t, map[string]string{"calc.toy": sinceCalc, "calc_test.toy": tests}, []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
	})
	fixture.WriteFile(t, filepath.Join(root, "limit_test.toy"), "LIMIT=1\n")

	got := unchangedSince(git.Adapter{}, fingerprinted{}, headConfig(), root, "calc.toy", sinceCalc)

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:2") {
		t.Errorf("got %+v, want test-weakened naming calc.toy:2", got)
	}
}

// A removal's end maps the last green first too, and is then judged (#1868).
func TestRemovalEndMapsTheLastGreenInTheChecksEnvironment(t *testing.T) {
	root := mapElsewhere(t, map[string]string{"calc.toy": sinceCalc, "calc_test.toy": sinceTests}, nil)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), strings.Replace(sinceCalc, "sub() {\n\techo $(($1 - $2))\n}\n", "", 1))
	c := headConfig()
	all := func(cov lang.CoverageMap) lastGreenRun {
		return selectionRun{s: mutation.NewSelection(fingerprinted{}, c, root, mutation.SelectionFacts{Map: cov}), vcs: git.Adapter{}}
	}

	got := lastGreenRunBy(git.Adapter{}, fingerprinted{}, c, root, "calc_test.toy", sinceAdd, all)

	if got.Verdict != "allow" {
		t.Errorf("got %+v, want allow", got)
	}
}

// A last green that cannot be mapped in the check's environment is the run's
// problem, and the deny names it with the way out (#1868, Q135).
func TestUnchangedSinceNamesTheFailedRunWithNoMap(t *testing.T) {
	root := helperElsewhere(t)

	got := unchangedSince(git.Adapter{}, elsewhereRunFails{}, headConfig(), root, "helper_test.toy", "check() {\n\t:\n}\n")

	if got.Cause != "todd-error" || !strings.Contains(got.Reason, "coverage map") || !strings.Contains(got.Reason, ": put helper_test.toy back to the last green's content") {
		t.Errorf("got %+v, want todd-error naming the coverage map run and the way out", got)
	}
}
