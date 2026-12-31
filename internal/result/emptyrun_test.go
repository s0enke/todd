package result

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// counting is asking that notes how many units each units run asks for.
type counting struct {
	asking
	sizes *[]int
}

func (k counting) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	*k.sizes = append(*k.sizes, len(units))
	return k.asking.UnitsCommand(limit, units)
}

// A red test edit beside a package that no file names (#2201): the package
// was the only one to run again, so todd starts no run at all.
func TestStateStartsNoRunOfNoUnits(t *testing.T) {
	root, l := besideUnbuilt(t, nil, built{name: "test_add", calc: toyCalc, toolchain: "ours"})
	k := counting{asking: l, sizes: &[]int{}}

	s, problem := State(runwire.Kept, git.Adapter{}, k, config(), root, map[string]string{"calc_test.toy": strings.Replace(toyTest, "= 5", "= 6", 1)}, false)

	if problem != "" || s.Result != lang.Red || slices.Contains(*k.sizes, 0) {
		t.Errorf("got %v %q, problem %q, units runs of %v units; want red and no run of 0 units", s.Result, s.Cause, problem, *k.sizes)
	}
}
