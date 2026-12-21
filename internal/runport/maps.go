// Package runport holds the ports the core asks its runs through (#1592).
// An adapter implements a port; the core knows the port only.
package runport

import "github.com/s0enke/todd/internal/lang"

// Tree is a project's tree: Root with Files set.
type Tree struct {
	Root  string
	Files map[string]string
}

// MapQ asks for the coverage map of a tree: the code each unit ran. Only
// are the units asked, every unit if nil. Also are units that run now
// beside them, every unit if All, each once (Q91): an adapter that keeps
// maps runs no other unit again.
type MapQ struct {
	Tree
	Only []lang.Unit
	Also []lang.Unit
	All  bool
}

// MapA is the answer to MapQ. Ran are the units the run gave results for:
// their pass or fail is the tree's. A run killed at the test timeout is
// TimedOut with a Problem; any failure is one Problem and no map.
type MapA struct {
	Map      lang.CoverageMap
	Ran      []lang.Unit
	TimedOut bool
	Problem  string
}

// Maps answers for the coverage map of a tree.
type Maps interface {
	Map(q MapQ) MapA
}

// UnitsMap asks m for the map of root with files set, of every unit: the
// question most of the core asks.
func UnitsMap(m Maps, root string, files map[string]string) (lang.CoverageMap, string) {
	a := m.Map(MapQ{Tree: Tree{Root: root, Files: files}})
	return a.Map, a.Problem
}
