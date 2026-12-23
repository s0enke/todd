package base

import (
	"testing"

	"github.com/s0enke/todd/internal/git"
)

// A test file new since the map in a dir the map has no package of is in a
// package the map can't tell, also below a dir it has one of (roborev
// 3271).
func TestGreenMapMovedNewTestFileBelowAPackage(t *testing.T) {
	mapped := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul}
	g := movedMap(t, with(mapped, "other/far/new_test.toy", movedNew), mapped, map[string]string{"calc/calc.toy": movedDeleted})

	if _, problem := g.Moved(git.Adapter{}); problem != movedLacks+"test_new to judge it against (#1315)" {
		t.Errorf("problem = %q, want test_new", problem)
	}
}

// A package may be the test file itself (a PHP class, #286): the map can
// tell that one.
func TestGreenMapMovedNewTestFileThatIsAPackage(t *testing.T) {
	mapped := map[string]string{"calc/calc.toy": movedCalc, "other/other.toy": mul}
	g := movedMap(t, with(mapped, "other/new_test.toy", movedNew), mapped, map[string]string{"calc/calc.toy": movedDeleted})
	g.Map.Packages["New"] = "other/new_test.toy"

	if _, problem := g.Moved(git.Adapter{}); problem != "" {
		t.Errorf("problem = %q, want none", problem)
	}
}
