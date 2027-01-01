package cached

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/s0enke/todd/internal/covermap"
)

// slowMaps is a store whose nearest kept map takes a second to read.
type slowMaps struct{ sizedMaps }

func (s slowMaps) Nearest(root string, now covermap.Tree) (covermap.Taken, bool) {
	time.Sleep(time.Second)
	return s.sizedMaps.Nearest(root, now)
}

// The map refresh line says how long the stale lists took (#1964): the ms
// from the start of the first stale read, after the nearest kept map is
// read, to the line. The clock is the bubble's.
func TestRefreshLineSaysHowLongTheStaleListsTook(t *testing.T) {
	for _, c := range []struct {
		name   string
		proven []sized
		want   string
	}{
		{"the kept map alone", nil, "map refresh [ms 20 gate open picked kept kept 2 proven []]"},
		{"two proven maps", []sized{{"a", 4, 3, false}, {"b", 4, 1, false}}, "map refresh [ms 60 gate open picked proven kept 2 proven [3 1]]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				store, row := slowMaps{sizedMaps{&sized{"kept", 4, 2, false}, c.proven}}, ""
				log := func(msg string, args ...any) { row += fmt.Sprint(msg, " ", args) }
				staleOf := func(from covermap.Taken) leftStale {
					time.Sleep(20 * time.Millisecond)
					return store.staleOf(from)
				}

				refreshStart(store, lined(log), "/root", covermap.Tree{}, staleOf)

				if row != c.want {
					t.Errorf("log %q, want %q", row, c.want)
				}
			})
		})
	}
}
