package check

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/result"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A removal is judged by the last green, here a record or T0 whose tree is
// not HEAD's: HEAD's map, kept or wiped, and a commit between its two steps
// do not change a verdict (#1422, ADR 0011).
func TestRemovalVerdictsWithoutAMapOfTheLastGreen(t *testing.T) {
	const low, high = "\tif [ \"$1\" -lt 10 ]; then\n\t\tf=1\n\tfi\n", "\tif [ \"$1\" -gt 100 ]; then\n\t\tf=0\n\tfi\n"
	fee := func(guards string) string { return "fee() {\n\tlocal f=$(($1 / 10))\n" + guards + "\techo $f\n}\n" }
	const feeTest = ". ./fee.toy\ntest_fee() {\n\t[ \"$(fee 50)\" = 5 ]\n}\n"
	const lowTest, highTest = "test_fee_min() {\n\t[ \"$(fee 5)\" = 1 ]\n}\n", "test_fee_free() {\n\t[ \"$(fee 200)\" = 0 ]\n}\n"
	green := map[string]string{"fee.toy": fee(low + high), "fee_test.toy": feeTest + lowTest + highTest}
	for i := range 8 {
		record, wiped, commit := i&1 != 0, i&2 != 0, i&4 != 0
		t.Run(fmt.Sprintf("record %v, HEAD's map wiped %v, commit %v", record, wiped, commit), func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root := fixture.Committed(t, map[string]string{"fee.toy": fee(""), "fee_test.toy": feeTest})
			l, c := toy.Toy{}, runner.LoadConfig()
			if m, _ := result.HeadMap(runwire.Kept, git.Adapter{}, l, runner.WithProject(git.Adapter{}, c, root), root); len(m.Units) != 1 {
				t.Fatalf("HEAD's map has the units %v, want test_fee", m.Units)
			}
			fixture.WriteFiles(t, root, green)
			base.Of(git.Adapter{}, l, root) // todd's first check: T0
			if record {
				r, _ := base.Next(l, base.Record{}, green, base.Step{Allowed: true, Green: true, Judged: true})
				if err := base.Save(root, r); err != nil {
					t.Fatal(err)
				}
			}
			step := func(file, content, cause string) {
				t.Helper()
				if wiped {
					cachedir.Remove(root, "head-map.json")
				}
				if v := Check(runwire.Broker, runwire.Kept, git.Adapter{}, l, c, root, file, content); v.Verdict != "allow" || v.Cause != cause {
					t.Fatalf("%s: got %s %q (reason %q), want allow %q", file, v.Verdict, v.Cause, v.Reason, cause)
				}
				fixture.WriteFile(t, filepath.Join(root, file), content)
			}

			step("fee.toy", fee(low), "removal")
			if commit {
				fixture.Git(t, root, "add", "-A")
				fixture.Git(t, root, "commit", "-qm", "between two steps")
			}
			step("fee_test.toy", feeTest+lowTest, "refactor") // the removal's green end
		})
	}
}
