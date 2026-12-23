package result

import (
	"sync"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// listing is the output of the adapter's package listing (DepsCommand) of
// the project in dir, run at the first call only: one listing serves the
// choice of the affected tests and the proven map saved after them (#1768).
func listing(l lang.Language, c runner.Config, dir string) func() ([]byte, error) {
	return sync.OnceValues(func() ([]byte, error) {
		stdout, _, _, err := c.Run(dir, c.TestTimeout, l.DepsCommand())
		return stdout, err
	})
}
