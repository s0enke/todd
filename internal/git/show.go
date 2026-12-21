package git

import (
	"os/exec"
	"path/filepath"
)

// Show is file as git shows it at rev (cycle.Rev.File). "./" reads file
// from root, which may be a subdir of the repo; a file rev lacks is an
// error.
func Show(rev string, file string, root string) ([]byte, error) {
	show := exec.Command("git", "show", rev+":./"+filepath.ToSlash(file))
	show.Dir = root
	return show.Output()
}
