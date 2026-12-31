package result

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// preexistingInSub is a project whose sub/test_add fails at T0, as the last
// green's map has it, beside a passing test_add in . (#1207).
func preexistingInSub(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	failing := "test_add() {\n\t[ 1 = 2 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "calc_test.toy": toyTest, "sub/calc_test.toy": failing})
	sum := sha256.Sum256([]byte(failing))
	last := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"sub/calc_test.toy": hex.EncodeToString(sum[:])}},
		Map: lang.CoverageMap{
			Packages: map[string]string{".": ".", "sub": "sub"},
			Units:    []lang.Unit{{Package: "sub", Test: "test_add", Failed: true, Ran: []lang.Block{{File: "sub/calc_test.toy", From: 1, To: 3}}}},
		},
	}
	if err := runwire.Kept.SaveLastGreen(root, last); err != nil {
		t.Fatal(err)
	}
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	return root
}

// A changed test_add in . leaves sub's pre-existing test_add failure out
// of the result (#1207): it is another unit, which no change touches.
func TestStateDirtyTestLeavesOtherPackagesFailureOut(t *testing.T) {
	root := preexistingInSub(t)
	c := config()
	c.T0 = true

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 1 1)\" = 2 ]\n}\n"}, false)

	if problem != "" || s.Result != lang.Green {
		t.Errorf("got %v %q, units %v; want green: sub's test_add failed at T0 and is not the changed test", s.Result, problem, s.Units)
	}
}
