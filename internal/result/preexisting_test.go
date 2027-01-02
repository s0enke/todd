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

// toyFailing is toyTest failing on its assertion.
const toyFailing = ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 6 ]\n}\n"

// preexisting is a project whose test_add fails at T0, as the last green's
// map has it, running calc.toy (#561).
func preexisting(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": toyCalc, "zero.toy": toyZero, "calc_test.toy": toyFailing})
	sum := sha256.Sum256([]byte(toyCalc))
	last := covermap.Taken{
		Tree: covermap.Tree{Files: map[string]string{"calc.toy": hex.EncodeToString(sum[:])}},
		Map:  lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_add", Failed: true, Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}}},
	}
	if err := runwire.Kept.SaveLastGreen(root, last); err != nil {
		t.Fatal(err)
	}
	base.Of(git.Adapter{}, toy.Toy{}, root) // todd's first check: T0
	return root
}

// A failing test that no change touches makes the result red: an edit of
// other code stays red (#1703).
func TestStatePreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"}, false)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add fails, also if the edit does not touch it", s.Result, problem, s.Units)
	}
}

// An edit of the code that a failing test ran leaves the result red (#561).
func TestStateTouchedPreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n"}, false)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: the edit changes calc.toy, which test_add ran", s.Result, problem, s.Units)
	}
}

// The affected run of a production edit on a red tree is red from a failing
// test that the edit does not touch too (#1703).
func TestStateAffectedPreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"}, true)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add fails, also if the edit does not touch it", s.Result, problem, s.Units)
	}
}

// A test edit that changes a helper runs its whole package: a failing test
// there that the edit does not touch makes the result red (#1703).
func TestStateHelpersPreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true
	helper := ". ./zero.toy\nhelp() {\n\ttrue\n}\ntest_zero() {\n\thelp\n\t[ \"$(zero)\" = 0 ]\n}\n"

	s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero_test.toy": helper}, false)

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add fails, also if the edit does not touch it", s.Result, problem, s.Units)
	}
}

// AfterGreen is red from a failing test that the edit does not touch (#1703).
func TestAfterGreenPreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true

	s, problem := AfterGreen(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"zero.toy": "zero() {\n\techo 1\n}\n"})

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: test_add fails, also if the edit does not touch it", s.Result, problem, s.Units)
	}
}

// The state before an edit is red from a failing test that the edit touches
// (#561).
func TestBeforeOfTouchedPreexistingFailure(t *testing.T) {
	root := preexisting(t)
	c := config()
	c.T0 = true

	s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, map[string]string{"calc.toy": "add() {\n\techo $(($2 + $1))\n}\n"})

	if problem != "" || s.Result != lang.Red {
		t.Errorf("got %v %q, units %v; want red: the edit changes calc.toy, which test_add ran", s.Result, problem, s.Units)
	}
}
