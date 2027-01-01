package added

import (
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testedit"
	"github.com/s0enke/todd/internal/testrun"
	"github.com/s0enke/todd/internal/vcs"
)

// Of are the mutants that no test of their own package detected before a
// test edit that only adds tests and an added test detects after
// it (Q58, #97, #623), in the code the added tests ran (for a new file: all
// the package's tests).
func Of(broker runner.MapsBroker, vcs vcs.VCS, l lang.Language, c runner.Config, root, file, content string) ([]lang.Mutant, string) {
	after := map[string]string{file: content}
	cov, problem := testrun.UnitsMap(broker.For(vcs, l, c), root, after)
	targets, sources := testedit.AddedTargets(l, root, cov, file, content)
	pkg, tests := testedit.EditedTests(cov, file, root, l, content)
	if tests == nil { // a new file: all its tests are added
		now, _ := l.Tests([]byte(content)) // parses: its tests ran
		tests = slices.Collect(maps.Keys(now))
	}
	var was []lang.Mutant
	if problem == "" {
		// The mutants are of the tree before the edit: its map chooses their
		// tests, none that the edit adds (#2126). No map: the selection logs
		// the whole package and why (#1326).
		reach, built := mutation.ListReachOfTargets(vcs, l, c, root, file, content, targets)
		sel := mutation.BoundSelection(broker.For(vcs, l, c), l, c, root, sources, mutation.SelectionFacts{File: file, Content: content, Reach: reach, Built: built, Calls: mutation.ListCalls(vcs, l, c, root, sources, targets)})
		// Pass one through the detection map (#660): the old tests' answers
		// hold while only test code elsewhere changed, or code outside the
		// reach of the package's tests (#1391).
		was, problem = mutation.PassOneMappedBy(broker, vcs, targets, l, sel, c, root, sources, func(lang.Mutant) bool {
			return true
		})
	}
	if problem != "" {
		return nil, problem
	}
	plans, problem := mutation.FullPlans(vcs, l, c, root, sources, was, cov)
	if problem != "" {
		return nil, problem
	}
	among := make(map[lang.Mutant][]lang.Unit, len(was))
	for i, m := range was {
		among[m] = plans[i].Among
	}
	units := func(m lang.Mutant) []lang.Unit { return Units(among[m], pkg, tests) }
	return Kills(was, units, func(ms []lang.Mutant, units func(lang.Mutant) []lang.Unit) ([]bool, string) {
		return mutation.Caught(vcs, l, c, nil, root, after, ms, units)
	})
}
