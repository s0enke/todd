package testruntest

import (
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/testrun"
)

// sharesTheSaved keeps the map of HEAD without a copy of its own.
type sharesTheSaved struct {
	KeptMaps
	head covermap.Taken
}

func (s *sharesTheSaved) SaveHead(_ string, c covermap.Taken) error {
	s.head = c
	return nil
}

func (s *sharesTheSaved) Head(string) (covermap.Taken, bool) { return copied(s.head), true }

// sharesTheAnswer hands out the latest map that it keeps, not a copy.
type sharesTheAnswer struct {
	KeptMaps
	latest covermap.Taken
}

func (s *sharesTheAnswer) Save(root string, c covermap.Taken) error {
	s.latest = copied(c)
	return s.KeptMaps.Save(root, c)
}

func (s *sharesTheAnswer) Latest(string) (covermap.Taken, bool) { return s.latest, true }

// dropsEachRoot drops the maps of every project.
type dropsEachRoot struct{ KeptMaps }

func (d *dropsEachRoot) DropLastGreen(string) { d.KeptMaps = KeptMaps{} }

// The rows refuse a store that shares memory with its caller, and one whose
// drop reaches another project (#1726).
func TestKeptRowsRefuse(t *testing.T) {
	for _, c := range []struct {
		store string
		k     testrun.KeptMaps
		row   string
	}{
		{"shares the saved map", &sharesTheSaved{}, "a change of an answer leaves the kept map"},
		{"shares its answer", &sharesTheAnswer{}, "a change of an answer leaves the kept map"},
		{"drops the maps of each root", &dropsEachRoot{}, "another root keeps its map of the last green after the drop"},
	} {
		t.Run(c.store, func(t *testing.T) {
			refused := false
			for _, r := range KeptRows {
				if r.Name == c.row {
					refused = r.Check(c.k, "/a", "/b") != nil
				}
			}
			if !refused {
				t.Errorf("the row %q takes a store that %s", c.row, c.store)
			}
		})
	}
}
