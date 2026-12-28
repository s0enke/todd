package mutation

import (
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// selfReachLister is toy with a listing in which each dir's tests reach
// only the dir.
type selfReachLister struct{ toy.Toy }

func (selfReachLister) DepsCommand() []string { return []string{"cat", "calc/calc_test.toy"} }

func (selfReachLister) TestDepDirs(_ []byte, dir string) (map[string]bool, error) {
	return map[string]bool{dir: true}, nil
}

// The listing is made only if the answers about a target can have the key
// of a reach (#1391): those about the root package and the edited test
// file's never do.
func TestListReachOfTargetsListsOnlyForATargetThatCanUseIt(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc/calc_test.toy": ". ./calc/calc.toy\n"})
	for _, tc := range []struct {
		name string
		dirs []string
		want bool
	}{
		{"no target", nil, false},
		{"the root and the edited test's package", []string{".", "calc"}, false},
		{"another package too", []string{".", "calc", "other"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			targets := map[string]cycle.Target{}
			for _, d := range tc.dirs {
				targets[d] = cycle.Target{}
			}

			reach, _ := ListReachOfTargets(git.Adapter{}, selfReachLister{}, runner.Config{TestTimeout: time.Minute}, root, "calc/calc_test.toy", ". ./calc/calc.toy\n# more\n", targets)

			if got := reach["other"]["other"]; got != tc.want || (reach != nil) != tc.want {
				t.Errorf("reach %v, want one: %v", reach, tc.want)
			}
		})
	}
}

// The package of an edited production file is listed too (#1800): a later
// edit outside its reach looks for the answers under the reach's key.
func TestListReachOfTargetsListsForTheEditedProductionFilesPackage(t *testing.T) {
	root := fixture.Committed(t, map[string]string{"calc/calc_test.toy": ". ./calc/calc.toy\n"})

	reach, _ := ListReachOfTargets(git.Adapter{}, selfReachLister{}, runner.Config{TestTimeout: time.Minute}, root, "calc/calc.toy", "add() {\n\techo 5\n}\n", map[string]cycle.Target{"calc": {}})

	if !reach["calc"]["calc"] {
		t.Errorf("reach %v, want calc's", reach)
	}
}
