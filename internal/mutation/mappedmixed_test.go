package mutation

import (
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// mixedRun is a mapped run whose run of funcs, logged to runs, gives
// report and problem, or without a problem the survivors full has for
// funcs (#1605).
func mixedRun(l partialReported, full map[string]string, runs *[][]string, report []byte, problem string) mappedRun {
	return mappedRun{
		argv:      func(f string) []string { return []string{"run", f} },
		survivors: l.ParseSurvivors,
		set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
			*runs = append(*runs, funcs)
			if problem != "" {
				known(report)
				return nil, problem
			}
			b := ""
			for _, f := range funcs {
				b += full[f]
			}
			ms, _ := parse([]byte(b))
			set := map[lang.Mutant]bool{}
			for _, m := range ms {
				set[m] = true
			}
			return set, ""
		},
	}
}

// TestMappedPackageOfLeavesOutAFunctionWithAVerdictAndAnUnsureMutant
// (#1605, roborev 1927): a function with one mutant killed and another
// timed out or unconfirmed in the helper's report gets no answer, so the
// second run runs it again; the other function's answer is kept.
func TestMappedPackageOfLeavesOutAFunctionWithAVerdictAndAnUnsureMutant(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nmul() {\n\tx=$(($1 * $2))\n\techo $x\n}\n"
	full := map[string]string{
		"add": "survived calc.toy 2 \techo $(($1 + $2))\n",
		"mul": "killed calc.toy 5 \tx=$(($1 * $2))\nsurvived calc.toy 6 \techo $x\n",
	}
	for _, kind := range []string{"timedout", "unconfirmed"} {
		t.Run(kind, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_calc() {\n\t:\n}\n"})
			l := partialReported{}
			c := runner.LoadConfig()
			c.TestTimeout, c.Cache = 10*time.Second, t.TempDir()
			all := func(lang.Mutant) bool { return true }
			var runs [][]string
			report := []byte(full["add"] + "killed calc.toy 5 \tx=$(($1 * $2))\n" + kind + " calc.toy 6 \techo $x\n")
			funcs := []string{"add", "mul"}

			mappedPackageOf(l, c, (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c), root, ".", funcs, "ids", map[string]string{}, map[string]string{}, all, mixedRun(l, full, &runs, report, "cut off"))
			left, _ := mappedPackageOf(l, c, (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c), root, ".", funcs, "ids", map[string]string{}, map[string]string{}, all, mixedRun(l, full, &runs, nil, ""))

			var lines []int
			for _, m := range left {
				lines = append(lines, m.Line)
			}
			slices.Sort(lines)
			if !slices.Equal(runs[1], []string{"mul"}) || !slices.Equal(lines, []int{2, 6}) {
				t.Errorf("second run of %v, survivors on lines %v; want a run of [mul], lines [2 6]", runs[1], lines)
			}
		})
	}
}
