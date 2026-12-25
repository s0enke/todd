package git

import (
	"os"
	"path/filepath"
	"strings"
)

// ChangedIn are the files that differ between base and dir, as git sees them
// in a checkout of the repo at root that has tree staged: those its diff
// against base names (a rename is both names), and the untracked ones it does
// not ignore, relative to root. dir is the dir of root in the files that
// ReadTree wrote. The index is one of its own outside the repo. False when a
// git command failed.
func (Adapter) ChangedIn(root, base, tree, dir string) ([]string, bool) {
	tmp, err := os.MkdirTemp("", "todd-index-")
	if err != nil {
		return nil, false
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	at, _ := command(root, "rev-parse", "--absolute-git-dir", "--show-cdup").Output()
	gitDir, up, _ := strings.Cut(strings.TrimSuffix(string(at), "\n"), "\n")
	var names []byte
	for _, args := range [][]string{
		{"read-tree", tree},
		{"diff", "--name-only", "-z", "--relative", "--no-renames", base, "--"},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		cmd := command(root, append([]string{"--git-dir=" + gitDir, "--work-tree=" + filepath.Join(dir, up)}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))
		out, err := cmd.Output()
		if err != nil {
			return nil, false
		}
		names = append(names, out...)
	}
	return strings.FieldsFunc(string(names), func(c rune) bool { return c == 0 }), true
}
