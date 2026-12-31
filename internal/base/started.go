package base

import (
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// DiskFiles are the files of root that the record lists, with their content
// on disk (path -> content).
func DiskFiles(vcs vcs.VCS, l Classifier, root string) map[string]string {
	return onDisk(vcs, root, vendorOf(l)...)
}

// SaveStart writes the record of files, root's tree, after todd's own run of
// it in a check with c, whatever the run's result (#2044), and beside it m,
// the map of that very run (#1700), with the tree's deps. Without a map (nil)
// the map there goes, as it is of an older tree. It says whether the record is
// saved: of a tree that the check may not save (Same, Q157), and if the
// record cannot be saved, it writes nothing.
func SaveStart(kept testrun.KeptMaps, vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, m *covermap.Taken) (saved bool) {
	r, _ := Next(l, Record{}, files, Step{})
	r = atHead(vcs, root, r, files)
	r.Base = vcs.UpstreamBase(root)
	if !Same(vcs, l, c, root) || Save(root, r) != nil { // asked last: the work above takes time too
		return false // the map there goes with the record there
	}
	kept.DropLastGreen(root) // also before a write, as that may fail: a reader of the test packages checks no versions
	if m == nil {
		return true
	}
	own := *m
	own.Deps, own.TestPackages = deps(vcs, l, c, root, nil)
	_ = kept.SaveLastGreen(root, own) // not saved: no map
	return true
}
