package mutation

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// cannedList is the listing of toy for the functions funcs of spareCalc at
// file, without a run of toy (#2254).
func cannedList(file string, funcs []string) ([]string, string) {
	report := ""
	for _, f := range funcs {
		switch f {
		case "add":
			report += "killed " + file + " 2 \tx=$1\nkilled " + file + " 3 \techo $((x + $2))\n"
		case "sub":
			report += "killed " + file + " 6 \techo $(($1 - $2))\n"
		}
	}
	return []string{"sh", "-c", `printf %s "$1" > report`, "sh", report}, "report"
}

// cannedUnits is the map run of toy for the tests of spareTests, or only for
// those of only unless it is nil, without a run of toy (#2254). Each test ran
// the lines of its function in the spareCalc at file. head is what the run
// prints first.
func cannedUnits(head, file string, only []lang.Unit) *lang.Analysis {
	names := []string{"test_add", "test_more", "test_sub"}
	if only != nil {
		names = nil
		for _, u := range only {
			names = append(names, u.Test)
		}
	}
	out := head
	for _, name := range names {
		lines := []int{2, 3}
		if name == "test_sub" {
			lines = []int{6}
		}
		for _, line := range lines {
			out += fmt.Sprintf("ran %s %d\n", file, line)
		}
		out += "took 2000\npass " + name + "\n"
	}
	return &lang.Analysis{Argv: []string{"sh", "-c", `printf %s "$1"`, "sh", out}}
}

// cannedSparing is sparing with a canned listing and a canned map run.
type cannedSparing struct{ sparing }

func (cannedSparing) MutantList(_ string, funcs []string) ([]string, string) {
	return cannedList("calc.toy", funcs)
}

func (cannedSparing) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	return cannedUnits("", "calc.toy", only)
}

func (cannedSparing) DepsCommand() []string { return []string{"true"} } // ParseDeps of toy reads no output

// cannedReads is sparingReads with a canned listing and a canned map run.
type cannedReads struct{ sparingReads }

func (cannedReads) MutantList(_ string, funcs []string) ([]string, string) {
	return cannedList("calc/calc.toy", funcs)
}

func (cannedReads) Units(_ time.Duration, only []lang.Unit) *lang.Analysis {
	return cannedUnits("package calc\n", "calc/calc.toy", only)
}

func (cannedReads) DepsCommand() []string { return []string{"true"} } // ParseDeps of toy reads no output

// cannedSpareRuns is spareRuns without a run of toy, for two passes that are
// not cut: the helper runs of the second one, and the lines that it gave as
// undetected.
func cannedSpareRuns(t *testing.T, first, second sparePass) (runs []string, survivors []int) {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir()) // the user's cache on macOS
	root := fixture.Committed(t, map[string]string{"calc.toy": spareCalc, "calc_test.toy": spareTests})
	c := runner.LoadConfig()
	c.TestTimeout, c.MutationTimeout, c.PassOne, c.Cache = time.Minute, time.Minute, true, t.TempDir()
	for _, p := range []sparePass{first, second} {
		runs, survivors = []string{}, []int{}
		l := cannedSparing{sparing{caught: p.caught, omitted: p.omitted, cut: "never", runs: &runs}}
		cov, passing := p.mapped()
		facts := SelectionFacts{Passing: passing}
		files := map[string]string{}
		if p.tests != "" {
			files["calc_test.toy"] = p.tests
			facts.File, facts.Content = "calc_test.toy", p.tests
		}
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		targets := map[string]cycle.Target{".": {Funcs: []string{"add", "sub"}}}
		left, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, targets, l, BoundSelection(testruntest.MapOf(cov), l, c, root, files, facts), c, root, files, func(lang.Mutant) bool {
			return true
		})
		if problem != "" {
			t.Fatal(problem)
		}
		for _, m := range left {
			survivors = append(survivors, m.Line)
		}
		slices.Sort(survivors)
	}
	return runs, survivors
}
