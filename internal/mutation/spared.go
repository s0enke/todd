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

// some says whether sp spares the run anything.
func (sp spared) some() bool { return len(sp.kept)+len(sp.only) > 0 }

// key is sp's part of a run's store key, so that the report of a run in part
// is not taken for a whole one; none if sp spares nothing.
func (sp spared) key() []string {
	if !sp.some() {
		return nil
	}
	b, _ := json.Marshal([]any{sp.kept, sp.only}) // sorted keys; strings and bools: no error
	return []string{fmt.Sprintf("spared %x", sha256.Sum256(b))}
}

// narrowed is pm with only the tests that sp leaves it: those of its own
// that are changed or new, at its limits, or, if none of its own is, all the
// changed and new tests at the run's limits. A test's data sets count as the
// test.
func (sp spared) narrowed(pm lang.PassOneMutant) lang.PassOneMutant {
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
	pm.Tests = own
	if own == nil {
		pm.Tests, pm.Limit, pm.CPULimit = only, 0, 0
	}
	return pm
}
