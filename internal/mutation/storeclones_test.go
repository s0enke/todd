package mutation

import (
	"fmt"
	"path/filepath"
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

// Each store hit of the mutation runs says whether the clone itself or
// another clone of the project stored the answer (#2084). Each case runs in
// one clone, and then as a new check in the same or in another clone.
func TestAStoreHitOfAMutationRunSaysWhoseItIs(t *testing.T) {
	calcTest := ". ./calc.toy\ntest_add() {\n\tadd 2 3\n}\ntest_weak() {\n\tadd 2 3\n}\n"
	files := map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n",
		"calc_test.toy": calcTest,
	}
	testless := map[string]string{
		"calc/calc.toy":    "add() {\n\tx=$1\n\techo $((x + $2))\n}\n",
		"e2e/e2e_test.toy": ". ./calc/calc.toy\ntest_e2e() {\n\t[ \"$(add 1 2)\" = 3 ]\n}\n",
	}
	add := removed("calc.toy", 2, "\techo $(($1 + $2))")
	unit := lang.Unit{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 1, To: 3}}}
	every := func(lang.Mutant) bool { return true }
	store := func(l lang.Language, c runner.Config, root string) runner.Config {
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		return c
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		store string
		run   func(c runner.Config, root, log string, edits map[string]string) string // the problem
	}{
		{"mutation report", files, "report", func(c runner.Config, root, log string, _ map[string]string) string {
			l := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
			c = store(l, c, root)
			_, problem := SetBy(runwire.Broker, git.Adapter{}, l, plainSelection(l, c, root), c, l.ParseSurvivors, root, ".", map[string]string{}, []string{"add"})
			return problem
		}},
		{"check of a package without tests", testless, "report", func(c runner.Config, root, _ string, _ map[string]string) string {
			l := checking{runs: &[]lang.PassOneRun{}}
			c = store(l, c, root)
			s := BoundSelection(testruntest.MapOf(testlessCov()), l, c, root, nil, SelectionFacts{})
			_, problem := PassOneBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{"calc": {Funcs: []string{"add"}}}, l, s, c, root, map[string]string{}, every)
			return problem
		}},
		{"detection map, pass one", files, "map pass one", func(c runner.Config, root, log string, _ map[string]string) string {
			l := mapped{killed: map[string][]lang.Mutant{"add": nil}, escaped: map[string][]lang.Mutant{"add": {add}}, log: log}
			c = store(l, c, root)
			_, problem := PassOneMappedBy(runwire.Broker, git.Adapter{}, map[string]cycle.Target{".": {Funcs: []string{"add"}}}, l, plainSelection(l, c, root), c, root, map[string]string{}, every)
			return problem
		}},
		{"detection map, pass two", files, "map pass two", func(c runner.Config, root, log string, edits map[string]string) string {
			l := passTwoUnits{log: log}
			cov := lang.CoverageMap{Units: []lang.Unit{unit}, Packages: map[string]string{".": "."}}
			_, _, problem := DetectedIn(git.Adapter{}, l, store(l, c, root), root, edits, []lang.Mutant{add}, cov)
			return problem
		}},
		{"one mutant", files, "mutant", func(c runner.Config, root, log string, _ map[string]string) string {
			l := passTwoUnits{log: log}
			problems := make([]string, 1)
			MutantResult(git.Adapter{}, problems, 0, l, store(l, c, root), root, map[string]string{}, func(lang.Mutant) []lang.Unit { return []lang.Unit{unit} }, add)
			return problems[0]
		}},
		{"caught in pass one", files, "pass one caught", func(c runner.Config, root, _ string, _ map[string]string) string {
			l := newCaughtPassOne("printf 'k m1\\ns m2\\n' > report")
			_, problem := caughtWithCPU(git.Adapter{}, l, store(fingerprinted{}, c, root), map[string]string{".": "."}, root, nil, []lang.Mutant{caughtInMutant("m1"), caughtInMutant("m2")}, func(lang.Mutant) []lang.Unit {
				return []lang.Unit{{Package: ".", Test: "test_weak"}}
			})
			return problem
		}},
	} {
		for whose, count := range map[string]string{"its own": "own 1, other <nil>", "another clone's": "own <nil>, other 1"} {
			t.Run(tc.name+", "+whose, func(t *testing.T) {
				t.Setenv("XDG_CACHE_HOME", t.TempDir()) // the killers go to the user cache
				t.Setenv("HOME", t.TempDir())           // macOS: os.UserCacheDir does not read XDG_CACHE_HOME
				first := fixture.Committed(t, tc.files)
				asking := first
				if whose != "its own" {
					asking = fixture.Committed(t, tc.files)
				}
				cache, log := t.TempDir(), filepath.Join(t.TempDir(), "runs.log")
				config := func(root string) runner.Config {
					c := runner.WithRoot(runner.ConfigFrom([]string{"TODD_CACHE=" + cache}), root)
					c.Project, c.TestTimeout, c.MutationTimeout = "one:", time.Minute, time.Minute
					c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")
					return c
				}
				if problem := tc.run(config(first), first, log, map[string]string{}); problem != "" {
					t.Fatal(problem)
				}
				c := config(asking)

				problem := tc.run(c, asking, log, map[string]string{"calc_test.toy": calcTest + "# again\n"})

				var hits []string
				for _, hit := range metricsNamed(t, c.Metrics, "store hit") {
					hits = append(hits, fmt.Sprintf("%v: own %v, other %v", hit["store"], hit["own_clone"], hit["other_clone"]))
				}
				if want := []string{tc.store + ": " + count}; problem != "" || !slices.Equal(hits, want) {
					t.Errorf("problem %q, hits %q; want %q", problem, hits, want)
				}
			})
		}
	}
}
