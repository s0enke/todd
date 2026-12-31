package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A production file came in outside the green gate (a trusted tool run, a
// merge): the last green moved over it, its map did not. The todd-error of
// a test edit judged against that last green names a way out, and the way
// out ends green (Q135, #1689).
func TestTheWayOutOfAStaleLastGreenMapEndsGreen(t *testing.T) {
	const (
		guard    = "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
		fee      = "fee() {\n\tlocal f=$(($1 / 10))\n" + guard + "\techo $f\n}\n"
		add      = "add() {\n\techo $(($1 + $2))\n}\n"
		outside  = "# add adds.\n" + add
		swapped  = "# add adds.\nadd() {\n\techo $(($2 + $1))\n}\n"
		addTest  = ". ./fee.toy\n. ./add.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		zeroTest = "test_zero() {\n\t[ \"$(add 2 0)\" = 2 ]\n}\n"
		freeTest = "test_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		redTest  = "test_red() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
		tests    = addTest + zeroTest + freeTest
		stale    = "the last green's map is of another version of add.toy"
		back     = " back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then "
		again    = "make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"
	)
	type edit struct{ file, content string }
	for _, tc := range []struct {
		name   string
		before []edit // allowed, up to the denied one
		denied edit
		want   string
		wayOut []edit // after the tests are HEAD's again
	}{
		{
			"amber to green",
			[]edit{{"fee_test.toy", strings.Replace(addTest+freeTest, "\t[ ", "\tif [ ", 1)}},
			edit{"fee_test.toy", addTest + freeTest},
			stale + ": put fee_test.toy" + back + "make the whole change in one edit (#1689)",
			nil,
		},
		{
			"a removal's end",
			[]edit{{"fee.toy", strings.Replace(fee, guard, "", 1)}},
			edit{"fee_test.toy", addTest + zeroTest},
			stale + ": put fee.toy" + back + again,
			[]edit{{"fee.toy", fee}, {"add.toy", swapped}, {"fee.toy", strings.Replace(fee, guard, "", 1)}},
		},
		{
			"the cycle's own test taken back",
			[]edit{{"fee_test.toy", tests + redTest}, {"add.toy", outside + "# It sums.\n"}},
			edit{"fee_test.toy", tests + "# All.\n"}, // HEAD's content would be allowed as such
			stale + " (#1187): put add.toy fee_test.toy" + back + again,
			[]edit{{"add.toy", outside}, {"add.toy", swapped}, {"fee_test.toy", tests + redTest}, {"add.toy", swapped + "# It sums.\n"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"fee.toy": fee, "add.toy": strings.Replace(add, "$1", "0 + $1", 1), "fee_test.toy": tests})
			c := runner.LoadConfig()
			step := func(e edit) {
				t.Helper()
				if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, e.file, e.content); v.Verdict != "allow" {
					t.Fatalf("%s: got %s %q (reason %q), want allow", e.file, v.Verdict, v.Cause, v.Reason)
				}
				fixture.WriteFile(t, filepath.Join(root, e.file), e.content)
			}
			step(edit{"add.toy", add}) // writes the last green's map
			fixture.WriteFile(t, filepath.Join(root, "add.toy"), outside)
			base.Recorded(runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "add.toy", outside, judge.Allowed("refactor", judge.State{Result: lang.Green}))
			for _, e := range tc.before {
				step(e)
			}

			if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, tc.denied.file, tc.denied.content); v.Cause != "todd-error" || v.Reason != tc.want {
				t.Fatalf("got %s %q (reason %q), want a todd-error %q", v.Verdict, v.Cause, v.Reason, tc.want)
			}

			fixture.Git(t, root, "checkout", "HEAD", "--", "fee_test.toy")
			for _, e := range tc.wayOut {
				step(e)
			}
			step(tc.denied)
		})
	}
}
