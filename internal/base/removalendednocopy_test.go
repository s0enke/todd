package base

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/cached"
)

// A project that cannot be copied with the end set, here because its file is
// under a link, leaves the end a test edit (#1384): the record and the map
// stay, and no latest map is saved.
func TestRemovalEndedRunCannotCopy(t *testing.T) {
	root, last, moved := feeStarted(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	repo := feeRepo(t, root)
	repo.Paths = append(repo.Paths, "linked")
	was, _ := Load(root)
	v := judge.Allowed("refactor", judge.State{Result: lang.Green})

	got := RemovalEndedRun(repo, toy.Toy{}, runner.LoadConfig(), root, filepath.Join("linked", "fee_test.toy"), feeEnd, v, moved, map[string]string{"fee.toy": feeRemoved})

	r, _ := Load(root)
	saved, _ := cachedir.Read[covermap.Taken](root, mapFile)
	_, latest := cached.Load(root)
	if got != v || !reflect.DeepEqual(r, was) || !reflect.DeepEqual(saved, last) || latest {
		t.Errorf("got %v, record %v, map %v, latest map %v; want %v, both kept, no latest map", got, r, saved, latest, v)
	}
}
