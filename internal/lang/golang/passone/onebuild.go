package main

import (
	"strconv"
	"time"
)

// switchedRun runs one switched mutant against the one-build binary bin in dir
// (#1118): TODD_MUTANT in the environment selects the mutant's cases, and it
// runs the mutant's own tests under its own limit, the outcome read as a
// verdict. run is injected so a test fakes the exec.
func switchedRun(dir, bin string, m mutant, run func(dir string, limit time.Duration, env []string, bin string, args ...string) outcome) string {
	limit := time.Duration(m.LimitMs) * time.Millisecond
	env := []string{"TODD_MUTANT=" + strconv.Itoa(m.N)}
	return verdict(run(dir, limit, env, bin, "-test.run="+selection(m.Tests), "-test.failfast"))
}
