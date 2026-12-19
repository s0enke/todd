package base

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/s0enke/todd/internal/cycle"
)

// LastGreenFile is since.File, and for a file the record holds no content
// of (NoContentError), the file at HEAD when its hash is the error's
// (#1589). The copy of the last green (Tree) and the key of its runs take
// it, so both agree.
func LastGreenFile(root string, since cycle.Base, file string) ([]byte, error) {
	b, err := since.File(root, file)
	var nc NoContentError
	if !errors.As(err, &nc) {
		return b, err
	}
	head, _ := cycle.Rev("HEAD").File(root, file)
	sum := sha256.Sum256(head)
	if hex.EncodeToString(sum[:]) != nc.Hash {
		return nil, err
	}
	return head, nil
}
