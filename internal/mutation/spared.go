package mutation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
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

// narrowed is pm with only the tests that sp leaves it. These are the changed
// and new tests among its own, at its limits. A changed or new test that is
// not in mapped, the names that the plan's map knows, joins them, because the
// plan could not choose it. If pm has none of these, it runs against all the
// changed and new tests. A run with a test that is not its own has the run's
// limits. A test's data sets count as the test.
func (sp spared) narrowed(pm lang.PassOneMutant, mapped map[string]bool) lang.PassOneMutant {
	only, ok := sp.only[pm.Mutant.ID]
	if !ok {
		return pm
	}
	var own []string
	for _, t := range pm.Tests {
		if slices.ContainsFunc(only, func(o string) bool { return lang.TopTest(o) == lang.TopTest(t) }) {
			own = append(own, t)
		}
	}
	planned := len(own)
	for _, o := range only {
		if !mapped[o] && !slices.Contains(own, o) {
			own = append(own, o)
		}
	}
	if own == nil {
		own = only
	}
	if len(own) > planned {
		pm.Limit, pm.CPULimit = 0, 0
	}
	pm.Tests = own
	return pm
}
