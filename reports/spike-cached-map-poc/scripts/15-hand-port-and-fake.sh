export PATH=/usr/local/bin:$PATH; cd /w 2>/dev/null || true
cd $W/repo
mkdir -p internal/runport/fake
cat > internal/runport/maps.go <<'GO'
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
GO
cat > internal/runport/fake/maps.go <<'GO'
// Package fake holds in-memory adapters of the run ports, for unit tests.
package fake

import "github.com/s0enke/todd/internal/runport"

// Maps answers each question with A and keeps the questions.
type Maps struct {
	A     runport.MapA
	Asked []runport.MapQ
}

func (m *Maps) Map(q runport.MapQ) runport.MapA {
	m.Asked = append(m.Asked, q)
	return m.A
}
GO
