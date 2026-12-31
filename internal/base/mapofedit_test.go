package base

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Without a map of its own, the last green has none for an edit's check:
// HEAD's is a cache of another tree (#1422, ADR 0011). A check with a
// commit as its base (#562) reads HEAD's.
func TestMapReadsHeadsForACommitOnly(t *testing.T) {
	for name, edit := range map[string]bool{"an edit's check": true, "a commit's check": false} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			t.Setenv("HOME", t.TempDir()) // os.UserCacheDir ignores XDG_CACHE_HOME on macOS
			root, repo := vcstest.Committed(t, map[string]string{"calc.toy": add, "calc_test.toy": tested})
			l, c := toy.Toy{}, runner.ForEdit(repo, runner.LoadConfig(), toy.Toy{}, root)
			c.T0 = edit
			if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: covermap.Tree{Environment: runner.MapEnvironment(l, c, root)}, Map: lang.CoverageMap{Units: []lang.Unit{{Package: ".", Test: "test_head"}}}}); err != nil {
				t.Fatal(err)
			}

			if m, ok := Map(runwire.Kept, l, c, root); ok == edit {
				t.Errorf("got the map (%v) of units %v, want HEAD's: %v", ok, m.Map.Units, !edit)
			}
		})
	}
}
