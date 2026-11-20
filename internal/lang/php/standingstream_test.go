package php

import (
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/lang"
)

// The standing command prints one answer per script (#856): the uses of
// constants and property defaults as lines, a declaration nothing uses
// with none, then the data providers' tests.
func TestParseStandingOfEachScript(t *testing.T) {
	got, err := PHP{}.ParseStanding([]byte(`[{"File": "src/Calc.php", "Line": 6, "Lines": [{"File": "src/Calc.php", "Line": 11}]}, {"File": "src/Calc.php", "Line": 7, "Lines": []}]` + "\n" +
		`[{"File": "src/Calc.php", "Line": 18, "Tests": [{"Package": "Tests\\Unit\\CalcTest", "Test": "testMultiplies"}]}]` + "\n"))

	want := map[lang.Line]lang.Stand{
		{File: "src/Calc.php", Line: 6}:  {Lines: []lang.Line{{File: "src/Calc.php", Line: 11}}},
		{File: "src/Calc.php", Line: 7}:  {Lines: []lang.Line{}},
		{File: "src/Calc.php", Line: 18}: {Tests: []lang.Unit{{Package: `Tests\Unit\CalcTest`, Test: "testMultiplies"}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v (%v), want %+v", got, err, want)
	}
}
