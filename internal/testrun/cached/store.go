package cached

import (
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// Files is the map store in files: the kept maps of a root in its cache
// directory.
type Files struct{}

func (Files) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	return Nearest(root, now)
}

func (Files) Save(root string, c covermap.Taken) error { return Save(root, c) }

func (Files) Latest(root string) (covermap.Taken, bool) { return Load(root) }

func (Files) Head(root string) (covermap.Taken, bool) { return LoadHead(root) }

func (Files) SaveHead(root string, c covermap.Taken) error { return SaveHead(root, c) }

func (Files) LastGreen(root string) (covermap.Taken, bool) {
	return cachedir.Read[covermap.Taken](root, "last-green-map.json")
}

func (Files) SaveLastGreen(root string, c covermap.Taken) error {
	return cachedir.Write(root, "last-green-map.json", c)
}
