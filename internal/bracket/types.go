// Package bracket snapshots a git working tree before a tool call and,
// after it, names the code paths the call changed and can put them back
// (#1467, #1468). It writes to a store of its own: an index and an object
// dir apart from the agent's, so the repo's index and objects stay as they
// are. What is code and whether a change stays is its caller's to say.
package bracket

const (
	Modified Status = "M"
	Added    Status = "A"
	Deleted  Status = "D"
)

// Status is what a call did to a path, as git's diff-tree says it.
type Status string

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

// Write is the one code change of c when it adds or changes exactly one
// code file (#1545): such a call is judged as a Write of that file.
func (c Call) Write() (Change, bool) {
	if len(c.Changes) != 1 || c.Changes[0].Status != Modified && c.Changes[0].Status != Added {
		return Change{}, false
	}
	return c.Changes[0], true
}
