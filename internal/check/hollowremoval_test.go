package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A broken test that also pinned a remaining function, after its failing
// assertion, may not go unchecked (spec #999 story 17, #1028): judged
// against the last green, the mutant of rate that no test left detects,
// moved back there, is one the deleted test detected: lost, at the end of
// the removal as at a step that leaves the tests red.
func TestHollowBrokenTestDeletion(t *testing.T) {
	const fee = "fee() {\n\tlocal f=$(($1 / 10))\n\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n\techo $f\n}\nrate() {\n\techo 7\n}\n"
	const hollow = "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ] && [ \"$(rate)\" = 7 ]\n}\n"
	const tests = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n" + hollow
	for _, tc := range []struct {
		name  string
		files map[string]string
	}{
		{"the end of the removal", map[string]string{"fee.toy": fee, "fee_test.toy": tests}},
		{"a step that leaves the tests red", map[string]string{"fee.toy": fee, "fee_test.toy": tests,
			"fee_more_test.toy": ". ./fee.toy\ntest_fee_free_at_300() {\n\t[ \"$(fee 300)\" = 0 ]\n}\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, tc.files)
			c := runner.LoadConfig()
			removed := "fee() {\n\tlocal f=$(($1 / 10))\n\techo $f\n}\nrate() {\n\techo 7\n}\n"
			if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee.toy", removed); v.Verdict != "allow" || v.Cause != "removal" {
				t.Fatalf("the removal: got %+v, want allow removal", v)
			}
			if err := os.WriteFile(filepath.Join(root, "fee.toy"), []byte(removed), 0o644); err != nil {
				t.Fatal(err)
			}

			got := Check(runwire.Broker, runwire.Kept, git.Adapter{}, toy.Toy{}, c, root, "fee_test.toy", strings.Replace(tests, hollow, "", 1))

			if got.Cause != "test-weakened" || !strings.Contains(got.Reason, "fee.toy:6") {
				t.Errorf("got %+v, want test-weakened naming rate's mutant at fee.toy:6", got)
			}
		})
	}
}
