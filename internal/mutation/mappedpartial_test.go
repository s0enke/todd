package mutation

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// partialReported is ided whose pass-one helper report also lists its
// unconfirmed mutants ("unconfirmed" records) and its timed-out ones
// ("timedout" records), as the Go helper's report does (#1605).
type partialReported struct{ ided }

func (partialReported) ParseUnconfirmed(b []byte) ([]lang.Mutant, error) {
	if strings.Contains(string(b), "garbled unconfirmed") {
		return nil, errors.New("garbled")
	}
	return recordsOf(b, "unconfirmed")
}

func (partialReported) PassOneFor(lang.PassOneRun) lang.Language { return nil }

func (partialReported) PassOneStats(b []byte) lang.PassOneStats {
	ms, _ := recordsOf(b, "timedout")
	return lang.PassOneStats{TimedOut: ms}
}

func (partialReported) PassOneFingerprint() string { return "" }

// recordsOf reads report b's records of kind as the toy reads survivors.
func recordsOf(b []byte, kind string) ([]lang.Mutant, error) {
	var out string
	for line := range strings.Lines(string(b)) {
		if rest, ok := strings.CutPrefix(line, kind+" "); ok {
			out += "survived " + rest
		}
	}
	return toy.Toy{}.ParseSurvivors([]byte(out))
}

// partialRun is a mapped run whose survivors, read by l, do not read in a
// report with a "garbled survivors" record. Its run of funcs, logged to
// runs, gives report and problem, or without a problem reads the records
// full has for funcs.
func partialRun(l partialReported, full map[string]string, runs *[][]string, report []byte, problem string) mappedRun {
	return mappedRun{
		argv: func(f string) []string { return []string{"run", f} },
		survivors: func(b []byte) ([]lang.Mutant, error) {
			if strings.Contains(string(b), "garbled survivors") {
				return nil, errors.New("garbled")
			}
			return l.ParseSurvivors(b)
		},
		set: func(known func([]byte), parse func([]byte) ([]lang.Mutant, error), funcs []string) (map[lang.Mutant]bool, string) {
			*runs = append(*runs, funcs)
			if problem != "" {
				if report != nil {
					known(report)
				}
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

// TestMappedPackageOfStoresTheOtherFunctionsBesideAProblem (#1605): a run
// whose helper report read but whose rerun alone failed gives the same
// problem, and stores the answers of the functions whose mutants all have
// a verdict in that report. A second run with the same keys takes them and
// runs only the rest; its verdicts are those of a full run. A function
// with a timed-out or unconfirmed mutant, a report with a mutant in none of
// the functions, a report whose survivors or unconfirmed mutants do not
// read, and no report store nothing.
func TestMappedPackageOfStoresTheOtherFunctionsBesideAProblem(t *testing.T) {
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\nmul() {\n\techo $(($1 * $2))\n}\nx=1\n"
	full := map[string]string{
		"add": "survived calc.toy 2 \techo $(($1 + $2))\n",
		"sub": "killed calc.toy 5 \techo $(($1 - $2))\n",
		"mul": "survived calc.toy 8 \techo $(($1 * $2))\n",
	}
	for _, tc := range []struct {
		name   string
		report string // the helper's report beside the problem; "": none
		second []string
	}{
		{"timed out", full["add"] + full["sub"] + "timedout calc.toy 8 \techo $(($1 * $2))\n", []string{"mul"}},
		{"unconfirmed", full["add"] + full["sub"] + "unconfirmed calc.toy 8 \techo $(($1 * $2))\n", []string{"mul"}},
		{"in no function", full["add"] + full["sub"] + full["mul"] + "survived calc.toy 10 x=1\n", []string{"add", "mul", "sub"}},
		{"timed out in no function", full["add"] + full["sub"] + full["mul"] + "timedout calc.toy 10 x=1\n", []string{"add", "mul", "sub"}},
		{"unconfirmed unreadable", full["add"] + full["sub"] + full["mul"] + "garbled unconfirmed\n", []string{"add", "mul", "sub"}},
		{"survivors unreadable", full["add"] + full["sub"] + full["mul"] + "garbled survivors\n", []string{"add", "mul", "sub"}},
		{"no report", "", []string{"add", "mul", "sub"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": calc, "calc_test.toy": ". ./calc.toy\ntest_calc() {\n\t:\n}\n"})
			l := partialReported{}
			c := runner.LoadConfig()
			c.TestTimeout, c.Cache = 10*time.Second, t.TempDir()
			all := func(lang.Mutant) bool { return true }
			var runs [][]string
			run := func(report []byte, problem string) mappedRun { return partialRun(l, full, &runs, report, problem) }
			var first []byte
			if tc.report != "" {
				first = []byte(tc.report)
			}
			funcs := []string{"add", "mul", "sub"}

			_, problem := mappedPackageOf(l, c, (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c), root, ".", funcs, "ids", map[string]string{}, map[string]string{}, all, run(first, "cut off"))
			left, again := mappedPackageOf(l, c, (&runner.OutcomeCache{Lang: l, Root: root}).Start(git.Adapter{}, c), root, ".", funcs, "ids", map[string]string{}, map[string]string{}, all, run(nil, ""))

			var lines []int
			for _, m := range left {
				lines = append(lines, m.Line)
			}
			slices.Sort(lines)
			if problem != "cut off" || again != "" || !slices.Equal(runs[1], tc.second) || !slices.Equal(lines, []int{2, 8}) {
				t.Errorf("problem %q, then %q; second run of %v, survivors on lines %v; want \"cut off\", none, a run of %v, lines [2 8]", problem, again, runs[1], lines, tc.second)
			}
		})
	}
}
