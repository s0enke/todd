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

// start starts the cache; nil outside a check.
func (oc *outcomeCache) start(c Config) *outcomes.Check {
	if oc == nil {
		return nil
	}
	oc.once.Do(func() {
		oc.c = outcomes.Start(c.cache, oc.l, outcomes.Run{Root: oc.root, ExecPrefix: c.execPrefix, Env: c.env}, func(argv []string) ([]byte, int, bool, error) {
			return run(c, oc.root, c.testTimeout, argv)
		})
	})
	return oc.c
}

// alone keeps other mutant runs out while a timed-out one runs again (#397).
var alone sync.RWMutex

// rerunTimeout is run's result. A run that timed out may only have been
// slow under load, so it runs once more, alone, and that result stands
// (#397); a mutant that hangs times out again.
func rerunTimeout(run func() (lang.Result, string, map[[2]string]bool, string)) (lang.Result, string, map[[2]string]bool, string) {
	alone.RLock()
	r, cause, results, problem := run()
	alone.RUnlock()
	if cause != "timeout" {
		return r, cause, results, problem
	}
	alone.Lock()
	defer alone.Unlock()
	return run()
}

// mutantResult is a Q71 mutant run through the check's outcome cache: a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74).
func mutantResult(problems []string, i int, l lang.Language, c Config, root string, set map[string]string, units func(lang.Mutant) []lang.Unit, m lang.Mutant) lang.Result {
	oc := c.outcomes.start(c)
	command := func(timeout string) []string { return l.UnitsCommand(timeout, units(m)) }
	if o, ok := oc.Get(set, command); ok {
		return o.Result
	}
	r, cause, results, problem := rerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
		return unitsRun(l, c, root, set, units(m))
	})
	oc.Put(set, command, outcomes.Outcome{Result: r, Cause: cause, Units: results})
	problems[i] = problem
	return r
}

// storedUnits is the stored run of units with files set, if a check stored
// one (#349); a hit is logged as a stored run.
func storedUnits(l lang.Language, c Config, set map[string]string, units []lang.Unit) (outcomes.Outcome, bool) {
	command := func(timeout string) []string { return l.UnitsCommand(timeout, units) }
	o, ok := c.outcomes.start(c).Get(set, command)
	if ok {
		logLine(c, "stored run", "argv", command(c.testTimeout))
	}
	return o, ok
}

// unitsOutcome is a pass-2 run through the check's outcome cache (#349): a
// run stored before does not run again, a new one is stored the moment it
// ends (Q74).
func unitsOutcome(l lang.Language, c Config, root string, set map[string]string, units []lang.Unit) (lang.Result, map[[2]string]bool, string) {
	if o, ok := storedUnits(l, c, set, units); ok {
		return o.Result, o.Units, ""
	}
	r, cause, results, problem := rerunTimeout(func() (lang.Result, string, map[[2]string]bool, string) {
		return unitsRun(l, c, root, set, units)
	})
	c.outcomes.start(c).Put(set, func(timeout string) []string { return l.UnitsCommand(timeout, units) }, outcomes.Outcome{Result: r, Cause: cause, Units: results})
	return r, results, problem
}
