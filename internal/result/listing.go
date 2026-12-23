package result

import (
	"sync"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// listing is the output of the adapter's package listing (DepsCommand) of
// the project in dir, run at the first call only: one listing serves the
// choice of the affected tests and the proven map saved after them (#1768).
// It is the check's own listing of the tree dir holds now, if there is one
// (#1834).
func listing(l lang.Language, c runner.Config, dir string) func() ([]byte, error) {
	list := c.Listing(dir, l.DepsCommand())
	return sync.OnceValues(func() ([]byte, error) {
		stdout, _, _, err := list()
		return stdout, err
	})
}
