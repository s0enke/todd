package vcs

// Status is what a call did to a path: Modified, Added or Deleted. An
// adapter may give another value for a change the port has no name for;
// such a change is neither a Write nor redone.
type Status string

const Modified Status = "M"

const Added Status = "A"

const Deleted Status = "D"

// Change is a path, relative to the store's root, and what the call did to it.
type Change struct {
	Path   string
	Status Status
}

// Call is a compared call: its trees before and after, its code changes,
// and whether a git ref or HEAD moved during it (a commit, a stash, a
// checkout), when a put-back of files would undo only half of git's change.
type Call struct {
	Before, After string
	Changes       []Change
	RefsMoved     bool
}

// Store is the Bracket's store behind the port (#1667): it snapshots the
// tree before a tool call, names the code paths the call changed, and can
// put them back or redo them.
type Store interface {
	// Snapshot records the tree before call id.
	Snapshot(id string) error
	// Compare is call id: the tree before it, the tree now, and the code
	// paths (code says which) that differ.
	Compare(id string, code func(path string) bool) (Call, error)
	// PutBack sets c's changed paths back to the tree before c: a
	// modified or deleted path gets its content back, an added one goes.
	PutBack(c Call) error
	// Redo sets c's added and modified paths, after a PutBack of c, to
	// the tree after c (#1545). A change of another Status is no Write:
	// Redo fails and redoes none of c's paths.
	Redo(c Call) error
	// File is path, relative to the store's root, as tree holds it;
	// fs.ErrNotExist when tree has no such path.
	File(tree, path string) ([]byte, error)
	// WithBase runs f with base, a revision of tree that the repository's
	// own VCS can read while f runs, as it can the store's other trees
	// (#1469). The core hands base to the tree check as the revision to
	// check out; with the Git adapter it is a commit id.
	WithBase(tree string, f func(base string)) error
}

// Write is the one code change of c when it adds or changes exactly one
// code file (#1545): such a call is judged as a Write of that file.
func (c Call) Write() (Change, bool) {
	if len(c.Changes) != 1 || c.Changes[0].Status != Modified && c.Changes[0].Status != Added {
		return Change{}, false
	}
	return c.Changes[0], true
}
