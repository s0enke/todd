package git

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// ReadTree writes the files of tree, a tree-ish as the repo at root names
// it, into dir, an empty dir, and gives the dir of root in it. git writes
// them as a checkout does, through an index of its own outside the repo, so
// nothing in .git changes. The error is git's message, trimmed.
func (Adapter) ReadTree(root, tree, dir string) (string, error) {
	tmp, err := os.MkdirTemp("", "todd-index-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	// A tree the repo does not know, or an option, reads as "", which
	// read-tree refuses.
	id, _ := command(root, "rev-parse", "--verify", "--end-of-options", tree).Output()
	for _, args := range [][]string{
		{"read-tree", strings.TrimSpace(string(id))},
		{"--work-tree=" + dir, "checkout-index", "-a", "-f"},
	} {
		cmd := command(root, args...)
		cmd.Env = append(cmd.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", errors.New(strings.TrimSpace(string(out)))
		}
	}
	return filepath.Join(dir, strings.TrimSpace(string(Prefix(root)))), nil
}
