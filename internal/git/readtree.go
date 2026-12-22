package git

import "strings"

// ReadTree checks out tree, a tree-ish as the repo at root names it, into
// the worktree dir, and gives git's output. A tree root does not know reads
// as "", which read-tree refuses: an error.
func ReadTree(root string, tree string, dir string) ([]byte, error) {
	id, _ := command(root, "rev-parse", "--verify", tree+"^{tree}").Output()
	return command(dir, "read-tree", "-u", "--reset", strings.TrimSpace(string(id))).CombinedOutput()
}
