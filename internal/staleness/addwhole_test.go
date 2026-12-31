package staleness

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
)

// A package that is gone gets no run (#823), and the packages after it still
// get theirs.
func TestAddWholeAfterAGonePackage(t *testing.T) {
	taken := covermap.Taken{Map: lang.CoverageMap{Packages: map[string]string{"calc": "calc", "gone": "gone", "sub": "sub"}}}
	now := covermap.Tree{Files: map[string]string{"calc/calc.go": "h1", "sub/sub.go": "h2"}}
	var got []lang.Unit

	addWhole(now, map[string]bool{"calc": true, "gone": true, "sub": true}, taken, func(u lang.Unit, cause string) {
		if cause != "whole_pkgs" {
			t.Errorf("%s: cause %s, want whole_pkgs", u.Package, cause)
		}
		got = append(got, u)
	})

	if want := []lang.Unit{{Package: "calc"}, {Package: "sub"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
