package base

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// A test with subtests has only units of its data sets in the map: changed
// since the map, it counts if one of them ran a changed production file
// (#1848), and only then (#1382).
func TestGreenMapMovedSubtests(t *testing.T) {
	const olderMul = "test_mul() {\n\tmul 9 9\n}\n"
	green := map[string]string{"calc/calc.toy": movedCalc, "calc/calc_test.toy": movedAdd + movedSub, "other/other.toy": mul, "other/other_test.toy": "test_mul() {\n\tmul 2 3\n}\n"}
	for _, tc := range []struct {
		name   string
		mapped map[string]string
		want   string
	}{
		{"one ran the changed file", with(green, "calc/calc_test.toy", movedAdd+movedOlder), movedLacks + "test_sub to judge it against (#1315)"},
		{"none ran it", with(green, "other/other_test.toy", olderMul), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := movedMap(t, green, tc.mapped, map[string]string{"calc/calc.toy": movedDeleted})
			g.Map.Units[1].Test = "test_sub/case"
			g.Map.Units[2].Test = "test_mul/case"

			if _, problem := g.Moved(git.Adapter{}); problem != tc.want {
				t.Errorf("problem = %q, want %q", problem, tc.want)
			}
		})
	}
}
