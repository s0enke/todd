package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A package listed whole runs every test and data set of it: a named unit
// of that package goes, before or after it (#816). Another package keeps
// its units.
func TestOnceDropsNamedUnitsOfAWholePackage(t *testing.T) {
	u := func(pkg, test string) lang.Unit { return lang.Unit{Package: pkg, Test: test} }

	got := once([]lang.Unit{u("p", "T/x"), u("p", ""), u("q", "T"), u("p", "U")})

	want := []lang.Unit{u("p", ""), u("q", "T")}
	if !slices.EqualFunc(got, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) {
		t.Errorf("once = %v, want %v", got, want)
	}
}
