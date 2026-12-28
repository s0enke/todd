package golang

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// The run of an unseen tree is that of Units and has the marker file, which
// makes the helper build every package. Units has no marker: a normal check
// makes no extra build (#2059).
func TestUnitsOfUnseenIsUnitsWithTheMarker(t *testing.T) {
	const marker = ".todd-units/unseen"
	for name, only := range map[string][]lang.Unit{
		"every unit": nil,
		"no unit":    {},
		"one unit":   {{Package: "example.com/calc", Test: "TestAdd"}},
	} {
		want := Go{}.Units(time.Minute, only)
		if _, ok := want.Files[marker]; ok {
			t.Errorf("%s: Units has the marker", name)
		}

		got := Go{}.UnitsOfUnseen(time.Minute, only)

		if _, ok := got.Files[marker]; !ok {
			t.Errorf("%s: UnitsOfUnseen has no marker", name)
		}
		delete(got.Files, marker)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %q and %d files, want those of Units: %q, %d", name, got.Argv, len(got.Files), want.Argv, len(want.Files))
		}
	}
}
