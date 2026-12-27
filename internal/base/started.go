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

// WriteStart writes the record of files, root's tree (DiskFiles), after
// todd's own run of it, whatever the run's result (#2044). mapped says the
// run built a map: the latest kept one, which goes beside the record with
// the tree's deps. Without one the map there goes, as it is of an older tree.
func WriteStart(vcs vcs.VCS, l lang.Language, c runner.Config, root string, files map[string]string, mapped bool) {
	r, _ := Next(l, Record{}, files, Step{})
	r = atHead(vcs, root, r, files)
	r.Base = vcs.UpstreamBase(root)
	_ = Save(root, r) // not saved: no record of this tree
	if !mapped {
		covcache.Remove(root, mapFile)
		return
	}
	m, _ := covcache.Load(root) // the run saved it
	m.Deps, m.TestPackages = deps(vcs, l, c, root, nil)
	_ = covcache.Write(root, mapFile, m) // not saved: a reader checks the map's versions, as with Recorded
}
