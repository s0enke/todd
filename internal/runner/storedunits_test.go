package runner

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
)

// askedUnits is toy whose units run notes the tests it is asked for, one
// line per run, and passes each, but a stop_ test, which fails and ends the
// run, as a failfast run does, and a gone_ test, which reports nothing. Its
// fingerprint lets a check store its runs.
type askedUnits struct {
	toy.Toy
	asked string
}

func (k askedUnits) UnitsCommand(_ func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	argv := []string{"sh", "-c", `log=$1; shift; echo "$*" >> "$log"; for t; do case $t in stop_*) echo "fail $t"; exit 0;; gone_*) ;; *) echo "pass $t";; esac; done`, "sh", k.asked}
	for _, u := range units {
		argv = append(argv, u.Test)
	}
	return argv
}

func (askedUnits) Fingerprint() []string { return []string{"echo", "asked"} }

// A units run takes each named test's stored result for the same tree
// (Q88, #594) and runs only the tests without one, none if each has one;
// it stores what its run reports, no more: a failfast stop leaves the rest
// unstored. A rest that gives zero tests is gone (Q2): the stored results
// decide. A whole package's unit, a run of all tests and a confirmation run
// (Q89) take nothing. A hit writes a "store hit" line.
func TestUnitsRunTakesStoredResults(t *testing.T) {
	unit := func(test string) lang.Unit { return lang.Unit{Package: ".", Test: test} }
	ab := []lang.Unit{unit("a"), unit("b")}
	for _, tc := range []struct {
		name          string
		first, second []lang.Unit
		confirm       bool
		asked         []string // by the second run, one line per run
		result        lang.Result
		hit           bool
	}{
		{"a test more", ab, append(slices.Clone(ab), unit("c")), false, []string{"c"}, lang.Green, true},
		{"each stored", ab, ab, false, nil, lang.Green, true},
		{"a failfast stop", []lang.Unit{unit("stop_a"), unit("b"), unit("c")}, []lang.Unit{unit("stop_a"), unit("b"), unit("c")}, false, []string{"b c"}, lang.Red, true},
		{"the rest gone", ab, append(slices.Clone(ab), unit("gone_c")), false, []string{"gone_c"}, lang.Green, true},
		{"a whole package", []lang.Unit{{Package: "."}}, []lang.Unit{{Package: "."}}, false, []string{""}, lang.Green, false},
		{"all tests", nil, nil, false, nil, lang.Amber, false}, // toy's own run: the fixture has no test
		{"a confirmation run", ab, ab, true, []string{"a b"}, lang.Green, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})
			k := askedUnits{asked: filepath.Join(t.TempDir(), "asked")}
			c := LoadConfig()
			c.Cache = t.TempDir()
			c.Outcomes = &OutcomeCache{Lang: k, Root: root}
			if _, _, _, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, tc.first); problem != "" {
				t.Fatal(problem)
			}
			before := askedLines(t, k.asked)
			c.Outcomes = &OutcomeCache{Lang: k, Root: root} // the next check
			c.Confirm = tc.confirm
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			r, _, results, problem := UnitsRunBy(git.Adapter{}, k, c, root, nil, tc.second)

			asked := askedLines(t, k.asked)[len(before):]
			hit := slices.ContainsFunc(records(t, c.Metrics), func(rec map[string]any) bool { return rec["msg"] == "store hit" && rec["store"] == "tests" })
			missing := 0 // a unit of the second run without a result, but a gone one
			for _, u := range tc.second {
				if _, ok := results[lang.UnitID{u.Package, u.Test}]; !ok && !strings.HasPrefix(u.Test, "gone_") {
					missing++
				}
			}
			if problem != "" || !slices.Equal(asked, tc.asked) || r != tc.result || hit != tc.hit || missing > 0 {
				t.Errorf("asked %q, result %v, results %v, store hit %v, problem %q; want %q, %v, a hit %v", asked, r, results, hit, problem, tc.asked, tc.result, tc.hit)
			}
		})
	}
}

// askedLines are the lines of the asked file, none before a run.
func askedLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}
