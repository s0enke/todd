package check

import (
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/runner"
)

// An edit check whose listing of the judged tree fails is todd's error: a
// testing helper's kind is unknown (Q104, Q128, #1684).
func TestEditCheckWhoseListingFailsIsAToddError(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("TODD_EXEC", "")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	add := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      add,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	l := failingListing{}

	got := checkEdit(git.Adapter{}, l, runner.ForEditOf(git.Adapter{}, runner.LoadConfig(), l, root), root, "calc.toy", add+"sub() {\n\techo $(($1 - $2))\n}\n")

	if got.Verdict != "deny" || got.Cause != "todd-error" || !strings.Contains(got.Reason, "dependency listing") {
		t.Errorf("got %+v, want deny todd-error naming the dependency listing", got)
	}
}
