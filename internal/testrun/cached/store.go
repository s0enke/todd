package cached

import (
	"github.com/s0enke/todd/internal/cachedir"
	"github.com/s0enke/todd/internal/covermap"
)

// Files is the map store in files: the kept maps of a root in its cache
// directory.
type Files struct{}

func (Files) Nearest(root string, now covermap.Tree) (covermap.Cache, bool) {
	return Nearest(root, now)
}

func (Files) Save(root string, c covermap.Cache) error { return Save(root, c) }

func (Files) Latest(root string) (covermap.Cache, bool) { return Load(root) }

func (Files) Head(root string) (covermap.Cache, bool) { return LoadHead(root) }

func (Files) SaveHead(root string, c covermap.Cache) error { return SaveHead(root, c) }

func (Files) LastGreen(root string) (covermap.Cache, bool) {
	return cachedir.Read[covermap.Cache](root, "last-green-map.json")
}

func (Files) SaveLastGreen(root string, c covermap.Cache) error {
	return cachedir.Write(root, "last-green-map.json", c)
}
