package base

import (
	"errors"
	"testing"

	"github.com/s0enke/todd/internal/vcs/vcstest"
)

// Record.File's error for a file it holds no content of carries the
// file's hash at the last green, and is still ErrNoContent (#1589).
func TestRecordFileNoContentCarriesTheHash(t *testing.T) {
	r := Record{Files: map[string]string{"data.txt": "abc"}}

	_, err := r.File(vcstest.Memory{T: t}, "", "data.txt")

	var nc NoContentError
	if !errors.As(err, &nc) || nc.Hash != "abc" || !errors.Is(err, ErrNoContent) {
		t.Errorf("got %v (%#v); want a NoContentError with hash abc that is ErrNoContent", err, nc)
	}
}
