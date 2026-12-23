package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// A green test edit adds a test the last green's map does not have. The
// todd-error of a later test edit that needs it names a way out, and the
// way out ends green (Q135, #1689).
func TestTheWayOutOfALastGreenMapWithoutATestEndsGreen(t *testing.T) {
	const (
		guard    = "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
		fee      = "fee() {\n\tlocal f=$(($1 / 10))\n" + guard + "\techo $f\n}\nadd() {\n\techo $(($1 + $2))\n}\n"
		feeTest  = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		freeTest = "test_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		addTest  = ". ./fee.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
		turned   = ". ./fee.toy\ntest_add() {\n\t[ 5 = \"$(add 2 3)\" ]\n}\n"
		redTest  = "test_red() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
		wayOut   = " back to the last green's content (git checkout HEAD -- <file>, if that content is committed; delete a file that is new since then), then make a green edit that changes production code, more than its comments (it maps the tree again), then make the change again (#1689)"
	)
	type edit struct{ file, content string }
	swapped := strings.Replace(fee, "$1 + $2", "$2 + $1", 1)
	for _, tc := range []struct {
		name  string
		cycle func(fee string) []edit // the last one is denied until the tree is mapped again
		want  string
	}{
		{"a removal's end", func(fee string) []edit {
			return []edit{{"fee.toy", strings.Replace(fee, guard, "", 1)}, {"fee_test.toy", feeTest}}
		}, "todd has no map of the last green's test_add to judge it against (#1315): put fee.toy" + wayOut},
		{"the cycle's own test taken back", func(fee string) []edit {
			return []edit{{"add_test.toy", turned + redTest}, {"fee.toy", fee + "# add adds.\n"}, {"add_test.toy", turned}}
		}, "todd has no map of the last green's test_add, changed since then, to judge it against (#1187): put add_test.toy fee.toy" + wayOut},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"fee.toy": strings.Replace(fee, "$1 / 10", "0 + $1 / 10", 1), "fee_test.toy": feeTest + freeTest})
			c := runner.LoadConfig()
			step := func(e edit) {
				t.Helper()
				if v := Check(git.Adapter{}, toy.Toy{}, c, root, e.file, e.content); v.Verdict != "allow" {
					t.Fatalf("%s: got %s %q (reason %q), want allow", e.file, v.Verdict, v.Cause, v.Reason)
				}
				fixture.WriteFile(t, filepath.Join(root, e.file), e.content)
			}
			step(edit{"fee.toy", fee}) // writes the last green's map
			step(edit{"add_test.toy", addTest})
			edits := tc.cycle(fee)
			last := edits[len(edits)-1]
			for _, e := range edits[:len(edits)-1] {
				step(e)
			}

			if v := Check(git.Adapter{}, toy.Toy{}, c, root, last.file, last.content); v.Cause != "todd-error" || v.Reason != tc.want {
				t.Fatalf("got %s %q (reason %q), want a todd-error %q", v.Verdict, v.Cause, v.Reason, tc.want)
			}

			step(edit{"fee.toy", fee})
			step(edit{"add_test.toy", addTest})
			step(edit{"fee.toy", swapped})
			for _, e := range tc.cycle(swapped) {
				step(e)
			}
		})
	}
}
