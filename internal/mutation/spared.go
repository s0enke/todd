package mutation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// spared is what stored answers spare a mutation run (#2135), by mutant id:
// a mutant of kept does not run, and one of only, which no test caught, runs
// only against the tests named there, the changed and new ones. Any other
// mutant runs against all its tests.
type spared struct {
	kept map[string]bool
	only map[string][]string
}

// any says whether sp spares the run anything.
func (sp spared) any() bool { return len(sp.kept)+len(sp.only) > 0 }

// key is sp's part of a run's store key, so that the report of a run in part
// is not taken for a whole one; none if sp spares nothing.
func (sp spared) key() []string {
	if !sp.any() {
		return nil
	}
	b, _ := json.Marshal([]any{sp.kept, sp.only}) // sorted keys; strings and bools: no error
	return []string{fmt.Sprintf("spared %x", sha256.Sum256(b))}
}

// within is sp for a run of tests (nil: every test). A mutant of only that
// needs a test outside the run is spared no test: the run did not check that
// test without a mutant, and its limits are not for it.
func (sp spared) within(tests []string) spared {
	if tests == nil {
		return sp
	}
	only := maps.Clone(sp.only)
	maps.DeleteFunc(only, func(_ string, needs []string) bool {
		return slices.ContainsFunc(needs, func(t string) bool { return !slices.Contains(tests, t) })
	})
	return spared{kept: sp.kept, only: only}
}

// inRun is pm with only those of its tests that a run of tests (nil: every
// test) has. The plan can hold another one: a unit that failed while it was
// mapped covers every line, but the run did not check its test without a
// mutant. With none left, pm has the tests and the limits of the run.
func inRun(pm lang.PassOneMutant, tests []string) lang.PassOneMutant {
	if tests == nil {
		return pm
	}
	var own []string
	for _, t := range pm.Tests {
		if slices.Contains(tests, t) || slices.Contains(tests, lang.TopTest(t)) {
			own = append(own, t)
		}
	}
	if len(own) == 0 {
		own, pm.Limit, pm.CPULimit = tests, 0, 0
	}
	pm.Tests = own
	return pm
}

// sameTest says whether test names a and b mean the same test: one name, or a
// test and one of its data sets. Two data sets are two tests.
func sameTest(a, b string) bool {
	return a == b || a == lang.TopTest(b) || b == lang.TopTest(a)
}

// narrowed is pm with only the tests that sp leaves it. These are the changed
// and new tests among its own, at its limits. A changed or new test that is
// not in mapped, the names that the plan's map knows, joins them, because the
// plan could not choose it. If the plan gives pm no changed or new test, it
// runs against all of them. A run with a test that is not its own has the
// run's limits.
func (sp spared) narrowed(pm lang.PassOneMutant, mapped map[string]bool) lang.PassOneMutant {
	only, ok := sp.only[pm.Mutant.ID]
	if !ok {
		return pm
	}
	var own []string
	for _, t := range pm.Tests {
		if slices.ContainsFunc(only, func(o string) bool { return sameTest(o, t) }) {
			own = append(own, t)
		}
	}
	planned := len(own)
	for _, o := range only {
		if (planned == 0 || !mapped[o]) && !slices.Contains(own, o) {
			own = append(own, o)
		}
	}
	if len(own) > planned {
		pm.Limit, pm.CPULimit = 0, 0
	}
	pm.Tests = own
	return pm
}
