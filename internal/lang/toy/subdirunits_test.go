package toy

import (
	"maps"
	"slices"
	"testing"
)

// A map run's units after a "package <dir>" record are that package's
// (#769), and every package the run lists is in the map, one without tests
// too, also from a run of only some units (#821); the root is ".".
func TestParseUnitsTakesEachUnitsPackage(t *testing.T) {
	packages := map[string]string{".": ".", "e2e": "e2e", "geo": "geo"}
	for name, c := range map[string]struct {
		stdout string
		want   []string
	}{
		"every unit": {"pass test_add\npackage e2e\npass test_e2e\npackage geo\n", []string{".:test_add", "e2e:test_e2e"}},
		"only one":   {"ran calc.toy 2\nran calc_test.toy 3\ntook 3755\npass test_add\npackage e2e\npackage geo\n", []string{".:test_add"}},
	} {
		t.Run(name, func(t *testing.T) {
			m, err := Toy{}.ParseUnits([]byte(c.stdout))

			var got []string
			for _, u := range m.Units {
				got = append(got, u.Package+":"+u.Test)
			}
			if err != nil || !slices.Equal(got, c.want) || !maps.Equal(m.Packages, packages) {
				t.Errorf("units %v, packages %v (%v); want %v, %v", got, m.Packages, err, c.want, packages)
			}
		})
	}
}
