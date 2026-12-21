package git

import "os/exec"

func Files(root string) ([]byte, error) {
	ls := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	ls.Dir = root
	out, err := ls.Output()
	return out, err
}
