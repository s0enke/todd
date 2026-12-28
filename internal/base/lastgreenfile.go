package base

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/vcs"
)

// LastGreenFile is since.File, and for a file the record holds no content
// of (NoContentError), the blob at the record's Head, else at its Base,
// whose hash is the error's (#1589, #1624). A record with no Head (one
// written before #1624, or a base that is no record) looks at the HEAD of
// now instead: the hash check keeps the answer exact. The copy of the last
// green (Tree) and the key of its runs take it, so both agree.
func LastGreenFile(vcs vcs.VCS, root string, since cycle.Base, file string) ([]byte, error) {
	b, err := since.File(vcs, root, file)
	var nc NoContentError
	if !errors.As(err, &nc) {
		return b, err
	}
	revs := []string{nc.Head}
	if nc.Base != "" { // at the empty rev the port would read git's index (#1999)
		revs = append(revs, nc.Base)
	}
	if nc.Head == "" {
		revs = []string{"HEAD"}
	}
	for _, rev := range revs {
		// The error is dropped for the check of an edit, which works without a
		// repo (Q86). The port of a checkpoint notes a failure (#2162).
		at, _ := cycle.Rev(rev).File(vcs, root, file)
		sum := sha256.Sum256(at)
		if hex.EncodeToString(sum[:]) == nc.Hash {
			return at, nil
		}
	}
	return nil, err
}
