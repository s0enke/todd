package git

import (
	"errors"
	"strings"
)

// ReadTree sets dir, a dir that Worktree gave, to the files of tree, a
// tree-ish as the repo at root names it. The error is git's message,
// trimmed.
func (Adapter) ReadTree(root, tree, dir string) error {
	if out, err := ReadTree(root, tree, dir); err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}

// ReadTree checks out tree, a tree-ish as the repo at root names it, into
// the worktree dir, and gives git's output. A tree root does not know reads
// as "", which read-tree refuses: an error.
func ReadTree(root string, tree string, dir string) ([]byte, error) {
	id, _ := command(root, "rev-parse", "--verify", tree+"^{tree}").Output()
	return command(dir, "read-tree", "-u", "--reset", strings.TrimSpace(string(id))).CombinedOutput()
}
