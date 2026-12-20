package git

import (
	"os/exec"
	"path/filepath"
)

func ShowPath(rev string, f string, root string) []byte {
	show := exec.Command("git", "show", rev+":./"+filepath.ToSlash(f)) // from root, not the repo's top
	show.Dir = root
	head, _ := show.Output()
	return head
}
