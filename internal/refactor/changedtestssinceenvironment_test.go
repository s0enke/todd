package refactor

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

const (
	helperFile  = "check() {\n\t:\n\t[ \"$1\" = \"$2\" ]\n}\n"
	helperUsers = ". ./calc.toy\n. ./helper_test.toy\ntest_add() {\n\tcheck \"$(add 2 3)\" 5\n}\ntest_sub() {\n\tcheck \"$(sub 3 2)\" 1\n}\n"
)

// helperElsewhere is a repo whose last green's map is of another
// environment, where no test ran the helper file, and whose helper now
// checks nothing.
func helperElsewhere(t *testing.T) string {
	t.Helper()
	root := mapElsewhere(t, map[string]string{"calc.toy": sinceCalc, "calc_test.toy": helperUsers, "helper_test.toy": helperFile}, []lang.Unit{
		{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
		{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
	})
	fixture.WriteFile(t, filepath.Join(root, "helper_test.toy"), "check() {\n\t:\n}\n")
	return root
}

// A last green's map of another environment is none, so the last green is
// mapped in the check's (#1833), also when the changed test file holds only
// a helper and so no test that the map could lack.
func TestChangedTestsSinceMapsTheLastGreenInTheChecksEnvironment(t *testing.T) {
	root := helperElsewhere(t)
	edit := strings.Replace(sinceCalc, "\techo $(($1 + $2))\n", "\tx=$(($2 + $1))\n\techo $x\n", 1)

	got := judge.OfLost(LostBeforeMove(runwire.Broker, runwire.Kept, git.Adapter{}, fingerprinted{}, headConfig(), root, "calc.toy", edit))

	if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "calc.toy:6") {
		t.Errorf("got %+v, want test-weakened naming calc.toy:6", got)
	}
}
