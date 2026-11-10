package check

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lost"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
)

// rerunLost is lost.Rerun through todd's own runs on root (#410): the
// mutants a test edit lost run again with the package's tests, as mutago
// counts a timeout as a kill. A map todd can't build has no tests, so
// mutago's kills stand.
func rerunLost(l lang.Language, c runner.Config, root, pkg string, missed, was map[lang.Mutant]bool) (map[lang.Mutant]bool, string) {
	cov, _ := runner.UnitsMap(l, c, root, nil)
	return lost.Rerun(missed, was, cov, pkg, func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return mutation.Caught(l, c, root, nil, ms, units)
	})
}
