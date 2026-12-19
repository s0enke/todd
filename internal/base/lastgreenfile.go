package base

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"

	"github.com/s0enke/todd/internal/cycle"
)

// LastGreenFile is since.File, and for a file the record holds no content
// of (ErrNoContent), the file at HEAD when its hash is the record's
// (#1589). The copy of the last green (Tree) and the key of its runs take
// it, so both agree.
func LastGreenFile(root string, since cycle.Base, file string) ([]byte, error) {
	b, err := since.File(root, file)
	if !errors.Is(err, ErrNoContent) {
		return b, err
	}
	r, _ := since.(Record) // only a record has no content of a file
	head, _ := cycle.Rev("HEAD").File(root, file)
	sum := sha256.Sum256(head)
	if hex.EncodeToString(sum[:]) != r.Files[filepath.ToSlash(file)] {
		return nil, err
	}
	return head, nil
}
