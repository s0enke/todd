package golang

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The only file of the units command is the source of the helper: the tests
// to run go on stdin (#1808).
func TestUnitsWritesOnlyTheSource(t *testing.T) {
	a := Go{}.Units(time.Minute, []lang.Unit{{Package: "p", Test: "TestA"}})

	if got := slices.Collect(maps.Keys(a.Files)); !slices.Equal(got, []string{".todd-units/main.go"}) {
		t.Errorf("files %q, want the source alone", got)
	}
}
