package git

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Excludes says patterns, in .gitignore syntax, exclude name, a path that
// need not exist, by git's own matcher; no .gitignore and no tracked file
// counts. Without a temp dir for git to read them from: false.
func (Adapter) Excludes(patterns, name string) bool {
	tmp, err := os.MkdirTemp("", "todd-patterns-")
	if err != nil {
		return false
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	file := filepath.Join(tmp, "excludes")
	_ = os.WriteFile(file, []byte(patterns), 0o600) // not written: git reads no pattern
	return Excludes(file, name)
}

// Excludes reports whether the exclude file excludesFile, in .gitignore
// syntax, excludes file, a path that need not exist. It asks git's own
// matcher in a fresh empty repo whose only excludes are excludesFile, so no
// .gitignore and no tracked file counts. A temp repo it cannot make or init
// excludes nothing: false then means no answer.
func Excludes(excludesFile string, file string) bool {
	tmp, _ := os.MkdirTemp("", "toddignore-")
	defer func() { _ = os.RemoveAll(tmp) }()
	return tmp != "" &&
		exec.Command("git", "-C", tmp, "init", "-q").Run() == nil &&
		exec.Command("git", "-C", tmp, "-c", "core.excludesFile="+excludesFile, "check-ignore", "-q", "--", file).Run() == nil
}
