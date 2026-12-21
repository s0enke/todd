package testruntest

import (
	"cmp"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
)

// KeptMaps is the map store in memory, for unit tests: the maps of each
// root, the one saved last first. It keeps every map.
type KeptMaps struct {
	kept map[string][]covermap.Cache
	head map[string]covermap.Cache
	last map[string]covermap.Cache
}

func (m *KeptMaps) LastGreen(root string) (covermap.Cache, bool) {
	c, ok := m.last[root]
	return c, ok
}

func (m *KeptMaps) SaveLastGreen(root string, c covermap.Cache) error {
	if m.last == nil {
		m.last = map[string]covermap.Cache{}
	}
	m.last[root] = c
	return nil
}

func (m *KeptMaps) Nearest(root string, now covermap.Tree) (covermap.Cache, bool) {
	if len(m.kept[root]) == 0 {
		return covermap.Cache{}, false
	}
	return slices.MinFunc(m.kept[root], func(a, b covermap.Cache) int {
		return cmp.Compare(covermap.Differing(a.Tree.Files, now.Files), covermap.Differing(b.Tree.Files, now.Files))
	}), true
}

func (m *KeptMaps) Save(root string, c covermap.Cache) error {
	if m.kept == nil {
		m.kept = map[string][]covermap.Cache{}
	}
	m.kept[root] = append([]covermap.Cache{c}, slices.DeleteFunc(m.kept[root], func(k covermap.Cache) bool {
		return maps.Equal(k.Tree.Files, c.Tree.Files) // one map per tree
	})...)
	return nil
}

// Latest is the map of root saved last.
func (m *KeptMaps) Latest(root string) (covermap.Cache, bool) {
	if len(m.kept[root]) == 0 {
		return covermap.Cache{}, false
	}
	return m.kept[root][0], true
}

func (m *KeptMaps) Head(root string) (covermap.Cache, bool) {
	c, ok := m.head[root]
	return c, ok
}

func (m *KeptMaps) SaveHead(root string, c covermap.Cache) error {
	if m.head == nil {
		m.head = map[string]covermap.Cache{}
	}
	m.head[root] = c
	return nil
}
