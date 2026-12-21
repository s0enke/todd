package git

import (
	"os/exec"
	"path/filepath"
)

func Show(rev string, file string, root string) ([]byte, error) {
	show := exec.Command("git", "show", rev+":./"+filepath.ToSlash(file))
	show.Dir = root
	return show.Output()
}
