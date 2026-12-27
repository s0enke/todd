package weakened

import (
	"reflect"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/lang"
)

// A test that the map holds as its data sets took the sum of their times and
// CPU times, and failed if one of them failed (#2058). One data set with no
// time leaves the test without one, and so for the CPU time (#1791). Units of
// other tests and of other packages do not count.
func TestMappedUnit(t *testing.T) {
	const s = time.Second
	for _, tc := range []struct {
		name string
		a, b lang.Unit // the data sets
		want lang.Unit
	}{
		{"both measured", lang.Unit{Elapsed: 2 * s, CPU: 1 * s}, lang.Unit{Elapsed: 5 * s, CPU: 3 * s}, lang.Unit{Elapsed: 7 * s, CPU: 4 * s}},
		{"first without a time", lang.Unit{CPU: 1 * s}, lang.Unit{Elapsed: 5 * s, CPU: 3 * s}, lang.Unit{CPU: 4 * s}},
		{"last without a time", lang.Unit{Elapsed: 2 * s, CPU: 1 * s}, lang.Unit{CPU: 3 * s}, lang.Unit{CPU: 4 * s}},
		{"first without a CPU time", lang.Unit{Elapsed: 2 * s}, lang.Unit{Elapsed: 5 * s, CPU: 3 * s}, lang.Unit{Elapsed: 7 * s}},
		{"last without a CPU time", lang.Unit{Elapsed: 2 * s, CPU: 1 * s}, lang.Unit{Elapsed: 5 * s}, lang.Unit{Elapsed: 7 * s}},
		{"first failed", lang.Unit{Elapsed: 2 * s, CPU: 1 * s, Failed: true}, lang.Unit{Elapsed: 5 * s, CPU: 3 * s}, lang.Unit{Elapsed: 7 * s, CPU: 4 * s, Failed: true}},
		{"last failed", lang.Unit{Elapsed: 2 * s, CPU: 1 * s}, lang.Unit{Elapsed: 5 * s, CPU: 3 * s, Failed: true}, lang.Unit{Elapsed: 7 * s, CPU: 4 * s, Failed: true}},
	} {
		tc.a.Package, tc.a.Test = toyPkg, "test_add/a"
		tc.b.Package, tc.b.Test = toyPkg, "test_add/b"
		tc.want.Package, tc.want.Test = toyPkg, "test_add"
		cov := lang.CoverageMap{Units: []lang.Unit{
			{Package: "other", Test: "test_add", Failed: true},
			tc.a, tc.b,
			{Package: toyPkg, Test: "test_sub", Failed: true},
		}}

		if got := mappedUnit(cov, toyPkg, "test_add"); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %+v; want %+v", tc.name, got, tc.want)
		}
	}
}
