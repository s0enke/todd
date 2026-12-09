package base

import "github.com/s0enke/todd/internal/covcache"

// T0 lives beside the record (#606): the tree before the first step since
// the last full check that ended at its dirty run.
const t0File = "t0.json"

// T0 reads the T0 of the project at root; ok is false without one.
func T0(root string) (Record, bool) {
	r, ok := covcache.Read[Record](root, t0File)
	return r, ok && r.Files != nil // Checked leaves an empty record
}

// Skipped writes root's tree as its T0, unless it has one: a step ended at
// its dirty run.
func Skipped(l Classifier, root string) {
	if _, ok := T0(root); ok {
		return
	}
	r, _ := Next(l, Record{}, onDisk(root), Step{})
	_ = covcache.Write(root, t0File, r) // not saved: the next step that builds finds no T0
}

// Checked drops the T0 of the project at root: a step ran its affected
// tests.
func Checked(root string) {
	_ = covcache.Write(root, t0File, Record{})
}
