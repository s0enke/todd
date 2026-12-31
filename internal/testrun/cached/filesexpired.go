package cached

import (
	"os"
	"time"

	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/outcomes"
)

// expired says whether the map in the file name of dir was saved longer ago
// than the age limit of the outcome store (#2082); a read does not renew it. A
// map without a file is expired too: nobody can read it.
func expired(dir, name string) bool {
	path, _ := cachedir.Path(dir, name) // no cache dir: "", which is no file
	info, err := os.Stat(path)
	return err != nil || outcomes.Expired(time.Since(info.ModTime()))
}
