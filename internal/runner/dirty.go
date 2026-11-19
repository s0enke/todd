package runner

import (
	"maps"
	"strings"
	"time"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/outcomes"
)

// Dirty is the dirty-tests run of names in shadow, a shadow copy with
// files set (Q59): it takes each name's stored units for the tree (Q88,
// #595) and runs only the other names, which builds every package, as one
// run of all of them would. A green or red run stores each name's units,
// none for a name that matched nothing, and each test's result, as a
// units run does. stdout is the run's: none if nothing ran.
func Dirty(l lang.Language, c Config, files map[string]string, shadow string, names []string) (r lang.Result, cause string, units map[[2]string]bool, stdout []byte) {
	store := c.Outcomes.Start(c)
	known := map[[2]string]bool{}
	var rest []string
	for _, n := range names {
		o, ok := store.Get(files, namedCommand(n))
		if !ok {
			rest = append(rest, n)
		}
		maps.Copy(known, o.Units)
	}
	if hits := len(names) - len(rest); hits > 0 {
		c.LogLine("store hit", "store", "tests", "hits", hits, "runs", len(rest)) // the hit rate (#698)
		if len(rest) == 0 {
			return settled(known), "", known, nil
		}
	}
	stdout, _, _, _ = c.Run(shadow, c.TestTimeout, l.NamedTestsCommand(c.TestTimeout, rest))
	r, cause = l.Parse(stdout)
	units = l.UnitResults(stdout)
	if cause == "" {
		for _, n := range rest {
			if own := ofName(units, n); len(own) > 0 {
				store.Put(files, namedCommand(n), outcomes.Outcome{Result: settled(own), Units: own})
			}
		}
	}
	putResults(c, files, units, cause)
	if len(known) == 0 {
		return r, cause, units, stdout
	}
	maps.Copy(known, units)
	if r == lang.Green || cause == "zero-tests" {
		r, cause = settled(known), ""
	}
	return r, cause, known, stdout
}

// namedCommand is a dirty run name's key in the store: the units a run of
// it gave on the tree, in any package, its data sets too.
func namedCommand(name string) outcomes.Command {
	return func(func([]lang.Unit) time.Duration) []string { return []string{"named", name} }
}

// ofName are the units of results that a run of the test name gave.
func ofName(results map[[2]string]bool, name string) map[[2]string]bool {
	own := map[[2]string]bool{}
	for u, passed := range results {
		if u[1] == name || strings.HasPrefix(u[1], name+"/") {
			own[u] = passed
		}
	}
	return own
}
