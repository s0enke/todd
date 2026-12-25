package refactor

import (
	"errors"
	"os"
	"path/filepath"
)

// packageEntries lists the package dir pkg, relative to root: none if it is
// not there, as before the edit that adds its first file (#1891).
func packageEntries(root, pkg string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(filepath.Join(root, pkg))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return entries, err
}
