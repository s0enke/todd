// Package testrun is the test run port: what the core asks of the project's
// test runs (#1597). An adapter implements it; the core knows the port only.
package testrun

import (
	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// MapQ asks for the coverage map of a tree: the code each unit ran. Also
// are units whose results the caller needs of this very tree, every unit if
// All: each runs now, once (Q91), or has a stored pass for this tree (Q98).
// For the others the map alone counts.
type MapQ struct {
	Root  string            // the project's root
	Files map[string]string // files set over the root's
	Also  []lang.Unit
	All   bool
	// Unseen says that todd has not run this tree: the project's tools are
	// then asked about it also when no unit has to run, or when todd cannot
	// read the tree for the map (#2065), and the units that failed in the
	// kept map run again (#2095).
	Unseen bool
}

// MapA is the answer to MapQ. Ran are the units a run gave results for, now
// or stored: their pass or fail is the tree's. A run killed at the test timeout is
// TimedOut with a Problem; any failure is one Problem and no map. Cause is
// the amber cause of a Problem that is a fact about the tree (compile-error,
// timeout), "" if the run did not take place, the check's deadline stopped it
// (#2044), or it was of no unit and killed at its limit: no test ran (#2065).
// Unbound says that the Problem is that the adapter gave no bindings of the
// tree: no test ran, and a run without a map is no way out (#2231).
// Tree is the tree that the run scanned (#2389), empty if there was no copy to
// scan, if the scan failed, and if the answer is Unbound.
type MapA struct {
	Map      lang.CoverageMap
	Tree     covermap.Tree
	Ran      []lang.Unit
	TimedOut bool
	Problem  string
	Cause    string
	Unbound  bool
}

// Maps answers for the coverage map of a tree.
type Maps interface {
	Map(q MapQ) MapA
}

// UnitsMap asks m for the map of root with files set: the question most of
// the core asks.
func UnitsMap(m Maps, root string, files map[string]string) (lang.CoverageMap, string) {
	a := m.Map(MapQ{Root: root, Files: files})
	return a.Map, a.Problem
}
