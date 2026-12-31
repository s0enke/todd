package check

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A green test edit adds a test the last green's map does not have. A later
// test edit that needs it is judged on the last green mapped again, with no
// todd-error and no way out to walk (#1197).
func TestATestTheLastGreensMapLacksIsMappedAgain(t *testing.T) {
	const (
		guard    = "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
		fee      = "fee() {\n\tlocal f=$(($1 / 10))\n" + guard + "\techo $f\n}\nadd() {\n\techo $(($1 + $2))\n}\n"
		feeTest  = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
		freeTest = "test_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
		addTest  = ". ./fee.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
		turned   = ". ./fee.toy\ntest_add() {\n\t[ 5 = \"$(add 2 3)\" ]\n}\n"
		redTest  = "test_red() {\n\t[ \"$(add 1 1)\" = 3 ]\n}\n"
	)
	type edit struct{ file, content string }
	for _, tc := range []struct {
		name  string
		cycle []edit // the last one needs test_add as it was at the last green
	}{
		{"a removal's end", []edit{{"fee.toy", strings.Replace(fee, guard, "", 1)}, {"fee_test.toy", feeTest}}},
		{"the cycle's own test taken back", []edit{{"add_test.toy", turned + redTest}, {"fee.toy", fee + "# add adds.\n"}, {"add_test.toy", turned}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"fee.toy": strings.Replace(fee, "$1 / 10", "0 + $1 / 10", 1), "fee_test.toy": feeTest + freeTest})
			c := runner.LoadConfig()
			for _, e := range append([]edit{
				{"fee.toy", fee}, // writes the last green's map
				{"add_test.toy", addTest},
			}, tc.cycle...) {
				if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, e.file, e.content); v.Verdict != "allow" {
					t.Fatalf("%s: got %s %q (reason %q), want allow", e.file, v.Verdict, v.Cause, v.Reason)
				}
				fixture.WriteFile(t, filepath.Join(root, e.file), e.content)
			}
		})
	}
}
