package git

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// ChangedNames are the files git's diff against rev names (with diffOpts),
// and the untracked ones it does not ignore, slash-separated and relative to
// root; ok is false when a git command failed, and its names are left out.
func ChangedNames(root, rev string, diffOpts ...string) (names []string, ok bool) {
	ok = true
	var out []byte
	for _, args := range [][]string{
		append(append([]string{"diff", "--name-only", "-z"}, diffOpts...), rev),
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		git := exec.Command("git", args...)
		git.Dir = root
		if b, err := git.Output(); err == nil {
			out = append(out, b...)
		} else {
			ok = false
		}
	}
	return strings.FieldsFunc(string(out), func(c rune) bool { return c == 0 }), ok
}

func Blob(rev string, file string, root string) ([]byte, error) {
	show := exec.Command("git", "show", rev+":./"+filepath.ToSlash(file))
	show.Dir = root
	return show.Output()
}
