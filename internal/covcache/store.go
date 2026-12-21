package covcache

import (
	"cmp"
	"maps"
	"slices"
)

// Files is the map store in files: the kept maps of a root in its cache
// directory.
type Files struct{}

func (Files) Nearest(root string, now Tree) (Cache, bool) { return Nearest(root, now) }

func (Files) Save(root string, c Cache) error { return Save(root, c) }

// Memory is the map store in memory, for unit tests: the maps of each
// root, the one saved last first. It keeps every map.
type Memory struct{ kept map[string][]Cache }

func (m *Memory) Nearest(root string, now Tree) (Cache, bool) {
	if len(m.kept[root]) == 0 {
		return Cache{}, false
	}
	return slices.MinFunc(m.kept[root], func(a, b Cache) int {
		return cmp.Compare(differing(a.Tree.Files, now.Files), differing(b.Tree.Files, now.Files))
	}), true
}

func (m *Memory) Save(root string, c Cache) error {
	if m.kept == nil {
		m.kept = map[string][]Cache{}
	}
	m.kept[root] = append([]Cache{c}, slices.DeleteFunc(m.kept[root], func(k Cache) bool {
		return maps.Equal(k.Tree.Files, c.Tree.Files) // one map per tree
	})...)
	return nil
}

// Latest is the map of root saved last.
func (m *Memory) Latest(root string) (Cache, bool) {
	if len(m.kept[root]) == 0 {
		return Cache{}, false
	}
	return m.kept[root][0], true
}
