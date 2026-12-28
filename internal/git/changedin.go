package git

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ChangedIn is ListChangedIn with false for an error.
func (a Adapter) ChangedIn(root, base, tree, dir string) ([]string, bool) {
	names, err := a.ListChangedIn(root, base, tree, dir)
	return names, err == nil
}

// ListChangedIn are the files that differ between base and dir, as git sees
// them in a checkout of the repo at root that has tree staged: those its diff
// against base names (a rename is both names), and the untracked ones it does
// not ignore, relative to root, each once. dir is the dir of root in the
// files that ReadTree wrote. The index is one of its own outside the repo; it
// has no stat data, so the diff refreshes it whatever the user's config says.
// The error is of the git command that failed, with git's message.
func (Adapter) ListChangedIn(root, base, tree, dir string) ([]string, error) {
	tmp, err := os.MkdirTemp("", "todd-index-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	at, _ := command(root, "rev-parse", "--absolute-git-dir", "--show-cdup").Output()
	gitDir, up, _ := strings.Cut(strings.TrimSuffix(string(at), "\n"), "\n")
	var names []byte
	for _, args := range [][]string{
		{"read-tree", "--end-of-options", tree},
		{"-c", "diff.autoRefreshIndex=true", "diff", "--name-only", "-z", "--relative", "--no-renames", base, "--"},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		cmd := command(root, append([]string{"--git-dir=" + gitDir, "--work-tree=" + filepath.Join(dir, up)}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "GIT_INDEX_FILE="+filepath.Join(tmp, "index"))
		out, err := run(cmd)
		if err != nil {
			return nil, err
		}
		names = append(names, out...)
	}
	all := strings.FieldsFunc(string(names), func(c rune) bool { return c == 0 })
	slices.Sort(all)
	return slices.Compact(all), nil
}
