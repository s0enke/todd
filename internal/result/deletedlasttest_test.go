package result

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/base"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runwire"
)

// The only test file of the project is deleted on disk before a production
// edit: no file names its package any more (#2201), but all tests still say
// that the project has none (#277).
func TestStateAfterTheLastTestFileIsDeleted(t *testing.T) {
	const file = "checks/checks_test.toy"
	for name, affected := range map[string]bool{"before-state": false, "affected": true} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy": toyCalc,
				file:       ". ./calc.toy\ntest_zero() {\n\t[ \"$(add 0 0)\" = 0 ]\n}\n",
			})
			base.Of(git.Adapter{}, toy.Toy{}, root)
			if s, problem := BeforeOf(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, nil); problem != "" || s.Result != lang.Green {
				t.Fatalf("before: %+v, problem %q", s, problem)
			}
			if err := os.Remove(filepath.Join(root, file)); err != nil {
				t.Fatal(err)
			}

			s, problem := State(runwire.Kept, git.Adapter{}, toy.Toy{}, config(), root, map[string]string{"calc.toy": toySwap}, affected)

			if problem != "" || s.Result != lang.Amber || s.Cause != "zero-tests" {
				t.Errorf("got %v %q, problem %q; want amber zero-tests", s.Result, s.Cause, problem)
			}
		})
	}
}
