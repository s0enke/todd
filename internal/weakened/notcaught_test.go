package weakened

import (
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
)

// A mutant the changed tests did not catch before the edit is no candidate:
// even when no passing test runs its line after, no run confirms its catch
// before (Q89), which would only find none.
func TestOfNotCaughtBeforeRunsNoConfirmation(t *testing.T) {
	root, log := toyProject(t)
	subRan := toyUnit("test_sub", false, toyLines(4, 6), lang.Block{File: "calc_test.toy", From: 9, To: 9})
	k := toyCanned{
		before: toyCoverage(toyUnit("test_add", false, toyLines(1, 3)), subRan),
		after:  toyCoverage(toyUnit("test_add", false), subRan),
		catch:  map[string]string{"test_sub": toySubLine},
		list:   toyListed(toyAdd, toySub),
		log:    log,
	}

	touched, lost, problem := Of(k, config(), root, "calc_test.toy", toyWeakAdd, judge.State{Result: lang.Red, Units: map[lang.UnitID]bool{{toyPkg, "test_add"}: true}})

	want := []string{"map", "list", "units+test_add", "units+test_add", "map"}
	if ran := runs(t, log); problem != "" || !slices.Equal(touched, []string{"test_add"}) || len(lost) != 0 || !slices.Equal(ran, want) {
		t.Errorf("got %v %v %q, runs %v; want test_add touched, nothing lost, runs %v", touched, ids(lost), problem, ran, want)
	}
}
