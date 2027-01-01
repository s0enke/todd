package staleness

import (
	"net"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
)

// A file that cannot be read is an error of Scan, so every unit reruns
// (#556). The file is a socket: root, as in Docker, cannot read it either.
func TestUnreadable(t *testing.T) {
	for _, name := range []string{"in.txt", "a_test.toy"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			l, err := net.Listen("unix", filepath.Join(root, name))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = l.Close() }()

			got, err := Scan(git.Adapter{}, root, toy.Toy{})

			if err == nil || got.Files[name] == "" {
				t.Errorf("hash %q, err %v; want a hash and an error", got.Files[name], err)
			}
		})
	}
}
