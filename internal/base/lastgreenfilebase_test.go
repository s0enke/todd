package base

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/vcs"
)

// noContentBase is a base that is no Record and holds only the hash of
// its one file.
type noContentBase struct{ hash string }

func (b noContentBase) File(root, f string) ([]byte, error) { return b.FileBy(nil, root, f) }
func (b noContentBase) FileBy(vcs.VCS, string, string) ([]byte, error) {
	return nil, NoContentError{Hash: b.hash}
}
func (noContentBase) ChangedBy(vcs.VCS, string) []string { return nil }

// LastGreenFile takes the hash from the no-content error, so any base
// that gives one works, a Record or not (#1589).
func TestLastGreenFileTakesTheHashFromTheError(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"a.txt": "1\n"})
	sum := sha256.Sum256([]byte("1\n"))

	b, err := LastGreenFile(git.Adapter{}, root, noContentBase{hex.EncodeToString(sum[:])}, "a.txt")

	if string(b) != "1\n" || err != nil {
		t.Errorf("got %q, %v; want HEAD's a.txt", b, err)
	}
}
