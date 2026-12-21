package refactor

import (
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// passingAt leaves out of each mutant's units those that failed while
// mapped and fail plainly in tree, the last green's copy, too: a failing
// test fails on every mutant, so it confirms no kill (#1505). One that
// failed only under coverage and passes plainly (#118) stays (roborev
// 1429). A mutant left with no unit is not detected, so it leaves moved
// and from with its mutant there: no units would run all. The plain run
// runs only when a unit failed while mapped; one that ends neither green
// nor red, as on a timeout, is a problem.
func passingAt(l lang.Language, c runner.Config, tree string, moved, from []lang.Mutant, units map[lang.Mutant][]lang.Unit) ([]lang.Mutant, []lang.Mutant, string) {
	return passingAtBy(plainRun(git.Adapter{}), l, c, tree, moved, from, units)
}
