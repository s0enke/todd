package git

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Hides reports whether root's current .toddignore hides file from
// the guard, even a file that does not exist yet (#1085). It asks git's own
// matcher in a fresh empty repo whose only excludes are that .toddignore, so
// .gitignore and tracked files do not count. A temp repo it cannot make or
// init hides nothing.
func Hides(root, file string) bool {
	tmp, _ := os.MkdirTemp("", "toddignore-")
	defer func() { _ = os.RemoveAll(tmp) }()
	ti := filepath.Join(root, ".toddignore")
	return tmp != "" &&
		exec.Command("git", "-C", tmp, "init", "-q").Run() == nil &&
		exec.Command("git", "-C", tmp, "-c", "core.excludesFile="+ti, "check-ignore", "-q", "--", file).Run() == nil
}
