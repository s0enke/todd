package git

import "os/exec"

// Files are the files of root that git tracks or does not ignore, as git
// ls-files -z gives them: NUL-separated and relative to root. Outside a
// repository git fails, and so does Files.
func Files(root string) ([]byte, error) {
	ls := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	ls.Dir = root
	out, err := ls.Output()
	return out, err
}
