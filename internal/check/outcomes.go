package check

import (
	"sync"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// outcomeCache is a check's outcome cache (#348) for language l in root,
// started at its first lookup: the toolchain fingerprint runs once per
// check.
type outcomeCache struct {
	l    lang.Language
	root string
	once sync.Once
	c    *outcomes.Check
}

// start starts the cache for the check of root; nil outside a check.
func (oc *outcomeCache) start(l lang.Language, c Config, root string) *outcomes.Check {
	if oc == nil {
		return nil
	}
	oc.once.Do(func() {
		oc.c = outcomes.Start(c.cache, l, outcomes.Run{Root: root, ExecPrefix: c.execPrefix, Env: c.env}, func(argv []string) ([]byte, int, bool, error) {
			return run(c, root, c.testTimeout, argv)
		})
	})
	return oc.c
}

// mutantResult is a Q71 mutant run through the check's outcome cache: a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74).
func mutantResult(problems []string, i int, l lang.Language, c Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	oc := c.outcomes.start(l, c, root)
	command := func(timeout string) []string { return l.UnitsCommand(timeout, units(m)) }
	if o, ok := oc.Get(set, command); ok {
		return o.Result
	}
	r, cause, results, problem := unitsRun(l, c, root, set, units(m))
	oc.Put(set, command, outcomes.Outcome{Result: r, Cause: cause, Units: results})
	problems[i] = problem
	return r
}
