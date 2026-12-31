package cached

import (
	"os"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/outcomes"
)

// expired says whether the map in the file name of dir was saved longer ago
// than the age limit of the outcome store (#2082). A map without a file has no
// age.
func expired(dir, name string) bool {
	path, _ := cachedir.Path(dir, name) // no cache dir: "", which has no age
	info, err := os.Stat(path)
	return err == nil && outcomes.Expired(time.Since(info.ModTime()))
}
