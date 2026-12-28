package git

import "path/filepath"

// show is file as git stores it at rev (Adapter.File). "./" reads file
// from root, which may be a subdir of the repo; a file rev lacks is an
// error, and so is a path that is a dir there (#1534). The error holds git's
// message (#2162).
func show(rev string, file string, root string) ([]byte, error) {
	return run(command(root, "cat-file", "blob", rev+":./"+filepath.ToSlash(file)))
}
