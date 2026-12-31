package base

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The end of a removal moves the last green and its map only while the
// files on disk are the ones that the check read at its start (Q157).
func TestRemovalEndedRunSavesOnlyTheTreeThatTheCheckRead(t *testing.T) {
	for _, tc := range []struct {
		name    string
		changed bool
	}{
		{"no file changed", false},
		{"another file changed", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			root, last, cov := feeStarted(t)
			repo := feeRepo(t, root)
			was, _ := Load(root)
			c := runner.LoadConfig()
			c.Read = maps.Clone(DiskFiles(repo, toy.Toy{}, root))
			if tc.changed {
				fixture.WriteFile(t, filepath.Join(root, "docs", "fee.txt"), "a fifth\n")
			}
			v := judge.Allowed("refactor", judge.State{Result: lang.Green})

			got := RemovalEndedRun(repo, toy.Toy{}, c, root, "fee_test.toy", feeEnd, v, cov, map[string]string{"fee.toy": feeRemoved})

			r, _ := Load(root)
			saved, _ := covcache.Read[covermap.Taken](root, mapFile)
			if stays := reflect.DeepEqual(r, was) && reflect.DeepEqual(saved, last); got != v || stays != tc.changed {
				t.Errorf("got %v, record %v, map %v; want %v, and both kept: %v", got, r, saved, v, tc.changed)
			}
		})
	}
}
