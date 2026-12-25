package git

import "path/filepath"

// Show is file as git stores it at rev (cycle.Rev.File). "./" reads file
// from root, which may be a subdir of the repo; a file rev lacks is an
// error, and so is a path that is a dir there (#1534).
func Show(rev string, file string, root string) ([]byte, error) {
	return command(root, "cat-file", "blob", rev+":./"+filepath.ToSlash(file)).Output()
}
