package php

import (
	"maps"
	"testing"
)

// PHP can load any file at run time, so each file is one that the tests can
// run, and its package is not known (#2201).
func TestPackagesOf(t *testing.T) {
	got, err := PHP{}.PackagesOf(nil, []string{"src/Calc.php", "tools/seed.php"})

	if want := map[string]string{"src/Calc.php": "", "tools/seed.php": ""}; err != nil || !maps.Equal(got, want) {
		t.Errorf("PackagesOf = %v, %v; want %v", got, err, want)
	}
}
