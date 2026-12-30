package base

import (
	"maps"
	"time"

	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/vcs"
)

// Same says whether a check with c may save the tree that it judged (Q157):
// the files on disk are still the ones it read at its start (c.Read; nil: not
// asked), and its deadline is not past.
func Same(vcs vcs.VCS, l Classifier, c runner.Config, root string) bool {
	if c.Read != nil && !maps.Equal(c.Read, DiskFiles(vcs, l, root)) {
		return false
	}
	return c.Until.IsZero() || time.Now().Before(c.Until) // asked last: the listing takes time too
}
