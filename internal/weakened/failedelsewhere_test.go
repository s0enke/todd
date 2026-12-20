package weakened

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A kept test that passed before in its package is touched, though a test
// of its name failed in another package (#352).
func TestOfKeptTestFailedOnlyElsewhere(t *testing.T) {
	root, log := toyProject(t)
	elsewhere := lang.Unit{Package: "other", Test: "test_add", Failed: true, Ran: []lang.Block{toyLines(1, 3)}}
	k := toyCanned{
		before:     toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6)), elsewhere),
		after:      toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), toyUnit("test_sub", false, toyLines(4, 6))),
		list:       toyListed(toyAdd, toySub),
		catch:      map[string]string{"test_add": toyAddLine, "test_sub": toySubLine},
		catchAfter: map[string]string{"test_sub": toySubLine},
		log:        log,
	}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	if !slices.Equal(touched, []string{"test_add"}) || !slices.Equal(ids(lost), []string{toyAdd.ID}) || problem != "" {
		t.Errorf("got %v %v %q; want test_add touched, add lost", touched, ids(lost), problem)
	}
}
