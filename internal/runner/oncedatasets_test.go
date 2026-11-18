package runner

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A data set listed with its test, or with a data set it is under, runs
// once, as part of that one (#816), by the prefix rule Forget has. Order
// stays, an exact repeat goes, and a name in another package, or one that
// only starts with a listed name, is another unit.
func TestOnceDropsADataSetOfAListedTest(t *testing.T) {
	u := func(pkg, test string) lang.Unit { return lang.Unit{Package: pkg, Test: test} }

	got := once([]lang.Unit{u("p", "T/x"), u("p", "T"), u("q", "T/x"), u("p", "U/y"), u("p", "U/y"), u("p", "V/x/y"), u("p", "V/x"), u("p", "TT/x")})

	want := []lang.Unit{u("p", "T"), u("q", "T/x"), u("p", "U/y"), u("p", "V/x"), u("p", "TT/x")}
	if !slices.EqualFunc(got, want, func(a, b lang.Unit) bool { return a.Package == b.Package && a.Test == b.Test }) {
		t.Errorf("once = %v, want %v", got, want)
	}
}
