package check

import (
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
	"github.com/s0enke/todd/internal/runner"
)

// mutantResult is a Q71 mutant run through the check's outcome cache: a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74).
func mutantResult(problems []string, i int, l lang.Language, c runner.Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	oc := c.Outcomes.Start(c)
	command := func(timeout string) []string { return l.UnitsCommand(timeout, units(m)) }
	if o, ok := oc.Get(set, command); ok {
		return o.Result
	}
	r, cause, results, problem := runner.RerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
		return runner.UnitsRun(l, c, root, set, units(m))
	})
	oc.Put(set, command, outcomes.Outcome{Result: r, Cause: cause, Units: results})
	problems[i] = problem
	return r
}
