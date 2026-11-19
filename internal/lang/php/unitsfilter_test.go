package php

import (
	"regexp"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// A unit's filter matches its test method, and each of its data sets,
// which Codeception names "<method> with data set ..." (#787).
func TestUnitsFilterMatchesDataSets(t *testing.T) {
	re := regexp.MustCompile(unitsFilter([]lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testAdds"}}))
	for _, name := range []string{`Tests\Unit\CalcTest:testAdds`, `Tests\Unit\CalcTest:testAdds with data set #0`} {
		if !re.MatchString(name) {
			t.Errorf("%s: no match, want the unit's filter to match it", name)
		}
	}
}
