package git

import (
	"os"
	"os/exec"
)

func Excludes(excludesFile string, file string) bool {
	tmp, _ := os.MkdirTemp("", "toddignore-")
	defer func() { _ = os.RemoveAll(tmp) }()
	return tmp != "" &&
		exec.Command("git", "-C", tmp, "init", "-q").Run() == nil &&
		exec.Command("git", "-C", tmp, "-c", "core.excludesFile="+excludesFile, "check-ignore", "-q", "--", file).Run() == nil
}
