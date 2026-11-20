package php

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// providers.php's answer reads as the tests standing for each line a data
// provider ran (#857), by the coverage map's unit names; what is no JSON
// is an error.
func TestParseStanding(t *testing.T) {
	got, err := PHP{}.ParseStanding([]byte(`[{"File": "src/Calc.php", "Line": 18, "Tests": [{"Package": "Tests\\Unit\\CalcTest", "Test": "testMultiplies"}]}]` + "\n"))
	_, bad := PHP{}.ParseStanding([]byte("not json"))

	want := map[lang.Line]lang.Stand{{File: "src/Calc.php", Line: 18}: {Tests: []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testMultiplies"}}}}
	if err != nil || !reflect.DeepEqual(got, want) || bad == nil {
		t.Errorf("got %v (%v), want %v; not json: %v", got, err, want, bad)
	}
}
