package base

import (
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/vcs"
)

// The skip base lives beside the record (#606): the tree before the first
// step since the last full check that ended at its dirty run.
const skipBaseFile = "skipbase.json"

// SkipBase reads the skip base of the project at root; ok is false without one.
func SkipBase(root string) (Record, bool) {
	r, ok := cachedir.Read[Record](root, skipBaseFile)
	return r, ok && r.Files != nil // Checked leaves an empty record
}

// Skipped writes root's tree as its skip base, unless it has one: a step
// ended at its dirty run. An error says the skip base could not be written.
func Skipped(vcs vcs.VCS, l Classifier, root string) error {
	if _, ok := SkipBase(root); ok {
		return nil
	}
	r, _ := Next(l, Record{}, onDisk(vcs, root, vendorOf(l)...), Step{})
	return cachedir.Write(root, skipBaseFile, r)
}

// Checked drops the skip base of the project at root: a step ran its affected
// tests.
func Checked(root string) {
	_ = cachedir.Write(root, skipBaseFile, Record{})
}
