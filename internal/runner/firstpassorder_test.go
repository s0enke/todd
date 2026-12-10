package runner

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A rerun's whole-package units with tests in the map run one at a time
// until one passes, the fastest first by their tests' time in the map and
// a package with an untimed test last (#418). A named unit and a package
// without tests in the map run plainly (Q3).
func TestFirstPassOrder(t *testing.T) {
	ms := time.Millisecond
	cov := lang.CoverageMap{Units: []lang.Unit{
		{Package: "p", Test: "T1", Elapsed: 10 * ms}, {Package: "p", Test: "T2", Elapsed: 20 * ms},
		{Package: "q", Test: "T", Elapsed: 25 * ms},
		{Package: "u", Test: "T2"}, {Package: "u", Test: "T", Elapsed: 1 * ms},
		{Package: "w", Test: "T", Elapsed: 40 * ms},
	}}
	units := []lang.Unit{{Package: "w"}, {Package: "p", Test: "TestX"}, {Package: "u"}, {Package: "p"}, {Package: "r"}, {Package: "q"}}

	plain, first := FirstPassOrder(units, cov)

	wantPlain := []lang.Unit{{Package: "p", Test: "TestX"}, {Package: "r"}}
	wantFirst := []lang.Unit{{Package: "q"}, {Package: "p"}, {Package: "w"}, {Package: "u"}}
	if !slices.EqualFunc(plain, wantPlain, sameUnit) || !slices.EqualFunc(first, wantFirst, sameUnit) {
		t.Errorf("got plain %v, first %v; want %v, %v", plain, first, wantPlain, wantFirst)
	}
}

// A rerun with no plain unit gives an empty run of units, not a run of all
// tests (nil).
func TestFirstPassOrderNoPlain(t *testing.T) {
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "T"}}}

	plain, _ := FirstPassOrder([]lang.Unit{{Package: "p"}}, cov)

	if plain == nil || len(plain) != 0 {
		t.Errorf("got plain %#v, want an empty, non-nil run", plain)
	}
}

func sameUnit(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }
