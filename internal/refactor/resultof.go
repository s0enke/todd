package refactor

import (
	"strings"

	"github.com/s0enke/todd/internal/lang"
)

// resultOf is whether id passed in a run with results, and whether the run
// tells: its own result, else the failure of its nearest ancestor test with
// a result, else the failure of its package's build. A data set whose
// parent fails before it runs gets no result of its own (#1632); its name
// has "/" between the levels, as lang.TopTest says. The answer holds for a
// unit the run selected, in a run that does not stop at its first failure:
// a unit it did not select or reach, below a failed ancestor, would read as
// failed (roborev 2200).
func resultOf(results map[lang.UnitID]bool, id lang.UnitID) (passed, ok bool) {
	if passed, ok := results[id]; ok {
		return passed, true
	}
	for test := id[1]; strings.Contains(test, "/"); {
		test = test[:strings.LastIndex(test, "/")]
		if passed, ok := results[lang.UnitID{id[0], test}]; ok {
			return false, !passed
		}
	}
	if passed, ok := results[lang.UnitID{id[0], ""}]; ok && !passed {
		return false, true
	}
	return false, false
}
