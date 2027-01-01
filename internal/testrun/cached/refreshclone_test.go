package cached

import (
	"fmt"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/savedby"
)

// clonedMaps is a store whose kept and proven maps are of these clones.
type clonedMaps struct {
	sizedMaps
	keptBy, provenBy savedby.Clone
}

func (s clonedMaps) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	c, ok := s.sizedMaps.Nearest(root, now)
	c.SavedBy = s.keptBy
	return c, ok
}

func (s clonedMaps) NearestProven(root string, now covermap.Tree) []covermap.Taken {
	proven := s.sizedMaps.NearestProven(root, now)
	for i := range proven {
		proven[i].SavedBy = s.provenBy
	}
	return proven
}

// The map refresh line says whether the clone or another one saved the picked
// map, and nothing if that is not known (#2084).
func TestTheRefreshLineSaysWhoseThePickedMapIs(t *testing.T) {
	for _, tc := range []struct {
		name             string
		proven           int // how many units the proven map leaves stale
		keptBy, provenBy savedby.Clone
		want             string // the end of the line
	}{
		{"its own kept map", 3, savedby.Own, savedby.Other, "picked kept kept 2 proven [3] clone own]"},
		{"a kept map of another clone", 3, savedby.Other, savedby.Own, "picked kept kept 2 proven [3] clone other]"},
		{"a kept map of no known clone", 3, savedby.Unknown, savedby.Other, "picked kept kept 2 proven [3]]"},
		{"its own proven map", 1, savedby.Other, savedby.Own, "picked proven kept 2 proven [1] clone own]"},
		{"a proven map of another clone", 1, savedby.Own, savedby.Other, "picked proven kept 2 proven [1] clone other]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := clonedMaps{sizedMaps{&sized{"kept", 4, 2, false}, []sized{{"a", 4, tc.proven, false}}}, tc.keptBy, tc.provenBy}
			staleOf := func(from covermap.Taken) leftStale {
				from.SavedBy = savedby.Unknown // the sized maps have none
				return store.staleOf(from)
			}
			line := ""
			log := func(msg string, args ...any) { line += fmt.Sprint(msg, " ", args) }

			refreshStart(store, lined(log), "/root", covermap.Tree{}, staleOf)

			if !strings.HasSuffix(line, tc.want) {
				t.Errorf("logged %q, want it to end with %q", line, tc.want)
			}
		})
	}
}
