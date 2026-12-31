package weakened

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/judge"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

func config() runner.Config {
	c := runner.LoadConfig()
	c.TestTimeout = 10 * time.Second
	c.Base = "HEAD"
	return c
}

// runs are the names of the runs in log, in order; none without it.
func runs(t *testing.T, log string) []string {
	t.Helper()
	b, err := os.ReadFile(log)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(string(b))
}

func ids(ms []lang.Mutant) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.ID)
	}
	slices.Sort(out)
	return out
}

// Of: the changed tests that still pass, and the mutants of the code they
// ran that they caught before the edit and no passing test catches after it.
func TestOf(t *testing.T) {
	addRan := toyUnit("test_add", false, toyLines(1, 3))
	subRan := toyUnit("test_sub", false, toyLines(4, 6), lang.Block{File: "calc_test.toy", From: 9, To: 9})
	catches := map[string]string{"test_add": toyAddLine, "test_sub": toySubLine}
	passes := func(tests ...string) map[lang.UnitID]bool {
		m := map[lang.UnitID]bool{}
		for _, t := range tests {
			m[lang.UnitID{toyPkg, t}] = true
		}
		return m
	}
	for _, c := range []struct {
		name          string
		content       string
		after         map[lang.UnitID]bool
		k             toyCanned
		touched, lost []string
		cands         []string // the lost candidates before confirmation; nil means same as lost
		problem       bool
		quiet         bool     // nothing runs
		runs          []string // these runs, unless nil
	}{
		{name: "no test changed", content: toyCommentary, after: passes("test_add", "test_sub"), quiet: true},
		{name: "changed test fails after", content: toyWeakAdd, after: map[lang.UnitID]bool{{toyPkg, "test_add"}: false}, quiet: true},
		{name: "weakened", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_sub": toySubLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		// A catch before the edit counts only once confirmed alone (Q89, #549).
		{name: "weakened, but caught by chance before", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_sub": toySubLine}, once: "once"},
			touched: []string{"test_add"}, cands: []string{toyAdd.ID}},
		{name: "still caught", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catchAfter: catches},
			touched: []string{"test_add"}},
		{name: "the changed tests first", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "both ran add", catchAfter: catches},
			touched: []string{"test_add"},
			runs:    []string{"map", "list", "units+test_add", "units+test_add", "map", "units+test_add", "units+test_add"}},
		{name: "another test catches it", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "both ran add", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}},
		{name: "a failed test runs no line", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "sub failed", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "no passing test runs its line", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "add ran nothing", catchAfter: catches},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "not caught before", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catch: map[string]string{"test_sub": toySubLine}},
			touched: []string{"test_add"}},
		{name: "only the code the changed tests ran", content: toyWeakAdd, after: passes("test_add"),
			k:       toyCanned{after: "ran", catch: map[string]string{"test_add": toyAddLine + "\n" + toySubLine, "test_sub": toySubLine}},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "deleted test", content: toyNoAdd, after: passes("test_sub"),
			k:       toyCanned{after: "sub ran", catchAfter: catches},
			touched: []string{"test_add"}, lost: []string{toyAdd.ID}},
		{name: "deleted test, another test catches it", content: toyNoAdd, after: passes("test_sub"),
			k:       toyCanned{after: "sub ran add", catchAfter: map[string]string{"test_sub": toyAddLine}},
			touched: []string{"test_add"}},
		{name: "deleted test failed before", content: toyNoAdd, after: passes("test_sub"),
			k: toyCanned{before: "add failed"}},
		{name: "changed helper", content: toyHelper, after: passes("test_add", "test_sub"),
			k:       toyCanned{after: "ran", catchAfter: map[string]string{"test_add": toyAddLine}},
			touched: []string{"test_sub"}, lost: []string{toySub.ID}},
		{name: "map fails on a failed build", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{mapFails: true, dirty: toyBroken}},
		{name: "map fails", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{mapFails: true, dirty: toyGreen}, problem: true},
		{name: "list fails", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{listFails: true}, touched: []string{"test_add"}, problem: true},
		{name: "mutant does not apply", content: toyWeakAdd, after: passes("test_add"),
			k: toyCanned{list: "bad"}, touched: []string{"test_add"}, problem: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			covs := map[string]string{
				"":                toyCoverage(addRan, subRan),
				"ran":             toyCoverage(addRan, subRan),
				"both ran add":    toyCoverage(addRan, toyUnit("test_sub", false, toyLines(1, 6))),
				"sub failed":      toyCoverage(addRan, toyUnit("test_sub", true)),
				"add ran nothing": toyCoverage(toyUnit("test_add", false), subRan),
				"sub ran":         toyCoverage(subRan),
				"sub ran add":     toyCoverage(toyUnit("test_sub", false, toyLines(1, 6))),
				"add failed":      toyCoverage(toyUnit("test_add", true, toyLines(1, 3)), subRan),
			}
			k := c.k
			k.log = log
			cfg := config()
			if k.once != "" { // by chance: with a store, whose catch must not stand either
				k.once = filepath.Join(t.TempDir(), k.once)
				cfg.Cache, cfg.Outcomes = t.TempDir(), &runner.OutcomeCache{Lang: k, Root: root}
			}
			k.before, k.after = covs[k.before], covs[k.after]
			if k.catch == nil {
				k.catch = catches
			}
			k.list = map[string]string{"": toyListed(toyAdd, toySub), "bad": toyListed(toyBad)}[k.list]

			touched, cands, lost, problem := OfLost(runwire.Broker, runwire.Kept, git.Adapter{}, k, cfg, root, "calc_test.toy", c.content, judge.State{Result: lang.Red, Units: c.after})

			slices.Sort(touched)
			ran := runs(t, log)
			wantCands := c.cands
			if wantCands == nil {
				wantCands = c.lost
			}
			if !slices.Equal(touched, c.touched) || !slices.Equal(ids(lost), c.lost) || !slices.Equal(ids(cands), wantCands) || (problem != "") != c.problem || c.quiet && ran != nil || c.runs != nil && !slices.Equal(ran, c.runs) {
				t.Errorf("got %v cands %v %v %q, runs %v; want %v cands %v %v, problem %v, quiet %v, runs %v", touched, ids(cands), ids(lost), problem, ran, c.touched, wantCands, c.lost, c.problem, c.quiet, c.runs)
			}
		})
	}
}
