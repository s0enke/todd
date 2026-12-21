package cached

import (
	"cmp"
	"maps"
	"slices"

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

// Memory is the map store in memory, for unit tests: the maps of each
// root, the one saved last first. It keeps every map.
type Memory struct {
	kept map[string][]covermap.Cache
	head map[string]covermap.Cache
}

func (m *Memory) Head(root string) (covermap.Cache, bool) {
	c, ok := m.head[root]
	return c, ok
}

func (m *Memory) SaveHead(root string, c covermap.Cache) error {
	if m.head == nil {
		m.head = map[string]covermap.Cache{}
	}
	m.head[root] = c
	return nil
}

func (m *Memory) Nearest(root string, now covermap.Tree) (covermap.Cache, bool) {
	if len(m.kept[root]) == 0 {
		return covermap.Cache{}, false
	}
	return slices.MinFunc(m.kept[root], func(a, b covermap.Cache) int {
		return cmp.Compare(differing(a.Tree.Files, now.Files), differing(b.Tree.Files, now.Files))
	}), true
}

func (m *Memory) Save(root string, c covermap.Cache) error {
	if m.kept == nil {
		m.kept = map[string][]covermap.Cache{}
	}
	m.kept[root] = append([]covermap.Cache{c}, slices.DeleteFunc(m.kept[root], func(k covermap.Cache) bool {
		return maps.Equal(k.Tree.Files, c.Tree.Files) // one map per tree
	})...)
	return nil
}

// Latest is the map of root saved last.
func (m *Memory) Latest(root string) (covermap.Cache, bool) {
	if len(m.kept[root]) == 0 {
		return covermap.Cache{}, false
	}
	return m.kept[root][0], true
}
