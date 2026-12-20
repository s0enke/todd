package weakened

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A kept test that passed before is touched, though another test of its
// package failed before (#352): only its own units say it failed.
func TestOfKeptTestBesideAFailedOne(t *testing.T) {
	root, log := toyProject(t)
	k := toyCanned{
		before: toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", true, toyLines(4, 6))),
		after:  toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", true, toyLines(4, 6))),
		list:   toyListed(toyAdd, toySub),
		catch:  map[string]string{"test_add": toyAddLine},
		log:    log,
	}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if !slices.Equal(touched, []string{"test_add"}) || !slices.Equal(ids(lost), []string{toyAdd.ID}) || problem != "" {
		t.Errorf("got %v %v %q; want test_add touched, add lost", touched, ids(lost), problem)
	}
}
