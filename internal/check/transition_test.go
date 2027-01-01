package check

import (
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// The units that failed after an edit with no result before it rerun on
// the tree before (Q67): one that passed there is broken, one that failed
// there too is not, and a rerun that cannot run is a final todd-error.
func TestTransitionRerunsBefore(t *testing.T) {
	after := judge.State{
		Result: lang.Red,
		Units:  map[lang.UnitID]bool{{".", "test_new"}: false, {".", "test_other"}: false},
		Dirty:  map[lang.UnitID]bool{{".", "test_new"}: true},

		Weakened: judge.Allow("red"), // the weakened-test check is done (#1338)
	}
	for _, tc := range []struct {
		name  string
		other string
		gone  bool
		cause string
	}{
		{"passed before", "[ 1 = 1 ]", false, "breaks-passing-test"},
		{"failed before too", "[ 1 = 2 ]", false, "red"},
		{"the rerun cannot run", "[ 1 = 1 ]", true, "todd-error"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{"other_test.toy": "test_other() {\n\t" + tc.other + "\n}\n"})
			if tc.gone {
				root = filepath.Join(t.TempDir(), "gone")
			}

			o := transition(runwire.Kept, git.Adapter{}, toy.Toy{}, runner.LoadConfig(), root, lang.Test, judge.State{}, after)

			if o.Next != judge.Final || o.Verdict.Cause != tc.cause {
				t.Errorf("got %v, want a final %s", o, tc.cause)
			}
		})
	}
}
