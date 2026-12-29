package base

import (
	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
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
func SaveStart(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, m *covcache.Cache) (saved bool) {
	r, _ := Next(l, Record{}, files, Step{})
	r = atHead(vcs, root, r, files)
	r.Base = vcs.UpstreamBase(root)
	if !Same(vcs, l, c, root) || Save(root, r) != nil { // asked last: the work above takes time too
		return false // the map there goes with the record there
	}
	if m == nil {
		covcache.Remove(root, mapFile)
		return true
	}
	own := *m
	own.Deps, own.TestPackages = deps(vcs, l, c, root, nil)
	_ = covcache.Write(root, mapFile, own) // not saved: a reader checks the map's versions, as with Recorded
	return true
}

// WriteStart writes the record of files, root's tree (DiskFiles), after
// todd's own run of it, whatever the run's result (#2044). mapped says the
// run built a map: the kept map nearest the tree goes beside the record with
// the tree's deps, as with Recorded. Without a map, or with none kept, the
// map there goes, as it is of an older tree. A record that cannot be saved
// is the error, and the map there stays.
func WriteStart(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mapped bool) error {
	r, _ := Next(l, Record{}, files, Step{})
	r = atHead(vcs, root, r, files)
	r.Base = vcs.UpstreamBase(root)
	if err := Save(root, r); err != nil {
		return err // the map there goes with the record there
	}
	m, ok := covcache.Nearest(root, covcache.Tree{Files: r.Files})
	if !mapped || !ok {
		covcache.Remove(root, mapFile)
		return nil
	}
	m.Deps, m.TestPackages = deps(vcs, l, c, root, nil)
	_ = covcache.Write(root, mapFile, m) // not saved: a reader checks the map's versions, as with Recorded
	return nil
}
