package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The checkpoint takes a file as test code only if the candidate tree's
// listing and HEAD's both mark its dir (Q104, #1684); a listing that fails
// is todd's error.
func TestCheckpointTakesADirBothTreesMark(t *testing.T) {
	const seed = "seed() {\n\techo 1\n}\n"
	for _, tc := range []struct {
		name    string
		l       lang.Language
		head    string // fixture/fixture.toy at HEAD
		verdict string
		cause   string
		reason  string // part of it
	}{
		{"HEAD marks it too", toy.Toy{}, "#toy:testing\n" + seed, "allow", "refactor", ""},
		{"only the candidate marks it", toy.Toy{}, seed, "deny", "untested-change", ""},
		{"the listing fails", failingListing{}, "#toy:testing\n" + seed, "deny", "todd-error", "dependency listing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"fixture/fixture.toy": tc.head,
			})
			fixture.WriteFile(t, filepath.Join(root, "fixture/fixture.toy"), "#toy:testing\n"+seed+"three() {\n\techo 3\n}\n")

			got := CheckTree(runwire.Broker, runwire.Kept, git.Adapter{}, tc.l, runner.LoadConfig(), root, "HEAD")

			if got.Verdict != tc.verdict || got.Cause != tc.cause || !strings.Contains(got.Reason, tc.reason) {
				t.Errorf("got %+v, want %s %s naming %q", got, tc.verdict, tc.cause, tc.reason)
			}
		})
	}
}
