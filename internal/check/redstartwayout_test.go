package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// After a red start and a change of production code, the fix of the failing
// test is denied test-passes. The step that works is to restore the production
// file, so the deny names that file, from the files changed since the start,
// and not the test file that differs from HEAD (#1703).
func TestTestPassesAfterARedStartNamesTheProductionFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	right := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": right, "notes.md": "notes"})
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), strings.Replace(right, "= 5", "= 9", 1))
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), strings.Replace(calc, "$1 + $2", "$2 + $1", 1))
	fixture.WriteFile(t, filepath.Join(root, "notes.md"), "more notes")
	markSeen(t, git.Adapter{}, toy.Toy{}, root)

	got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, "calc_test.toy", right+"# the sum\n")

	want := ". The tests were red at the start, and production code changed since then. Put calc.toy back to its content at the start, then make this edit again. If that content is committed, git checkout HEAD -- <file> does it. Delete a file that is new since the start. Or make the failing test pass with production code (#1703)"
	if got.Cause != "test-passes" || !strings.HasSuffix(got.Reason, want) || got.Reason == want || strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got %s %q (reason %q), want test-passes with its own reason, then %q", got.Verdict, got.Cause, got.Reason, want)
	}
}

// The fix of the failing test moves the record to a green tree and leaves the
// red map beside it (base.TestEdited). A later test-passes deny is then not
// about the red start, so it gets the hint of a green base (#1703).
func TestTestPassesAfterTheFixOfARedStartGetsTheHintOfAGreenBase(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // os.UserCacheDir on macOS
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	right := ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": strings.Replace(right, "= 5", "= 9", 1)})
	makeStart(t, git.Adapter{}, toy.Toy{}, root)
	c := runner.LoadConfig()
	c.MutantsOff = true // whatever TODD_MUTANTS says here: with mutants the check of the fix makes a new map
	if fix := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "calc_test.toy", right); fix.Verdict != "allow" || fix.After != "green" {
		t.Fatalf("got %s %q after %q (reason %q), want the fix allowed, green", fix.Verdict, fix.Cause, fix.After, fix.Reason)
	}
	fixture.WriteFile(t, filepath.Join(root, "calc_test.toy"), right)
	fixture.WriteFile(t, filepath.Join(root, "calc.toy"), strings.Replace(calc, "$1 + $2", "$2 + $1", 1))

	got := wayOut(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), judge.Verdict{Verdict: "deny", Cause: "test-passes"}, root)

	if strings.Contains(got.Reason, "red at the start") || !strings.Contains(got.Reason, "calc_test.toy") {
		t.Errorf("got the reason %q, want the hint that names calc_test.toy", got.Reason)
	}
}
