package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/functionkey"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// The narrow keys of an answer of the detection map are a contract with the
// stores on disk too (#1596): the tree of each leaves out the files that it
// does not cover, and the function key (#2069) ends with the code that counts.
func TestStoredNarrowKeys(t *testing.T) {
	r := newCallsCheck(t)
	r.run(t)
	p, why := functionkey.Of(r.k, "calc", map[string]string{"calc/calc.toy": callsCalc, "lib/lib.toy": callsLib}, r.facts.Calls.Of["calc"])
	if why != "" {
		t.Fatal(why)
	}
	code, why := p.Key("add")
	if why != "" {
		t.Fatal(why)
	}
	argv, _ := r.k.Mutation("calc", []string{"add"})
	command := append([]string{"detection map, pass one", "calc", "add", ""}, argv...)
	for _, tc := range []struct {
		name    string
		without []string // the production files that the tree of the key leaves out
		key     []string
	}{
		{"functions", []string{"calc/calc.toy", "lib/lib.toy", "other/other.toy"}, slices.Concat(command, []string{code})},
		{"reach", []string{"other/other.toy"}, command},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := r.c
			c.Outcomes = &runner.OutcomeCache{Lang: r.k, Root: r.root}
			oc := c.Outcomes.Start(git.Adapter{}, c).Production(func(path string) bool {
				return r.k.Classify(path) == lang.Test || slices.Contains(tc.without, path)
			})
			if _, _, ok := oc.ReportFrom(nil, func(func([]lang.Unit) time.Duration) []string { return tc.key }); !ok {
				t.Errorf("nothing is stored under %q", tc.key)
			}
		})
	}
}
