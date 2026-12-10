package mutation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// recordedToy is toy that keeps the units of each run of named units, its
// runs stopping at the first failing test (lang.FailFast) as Go's do.
type recordedToy struct {
	toy.Toy
	mu   *sync.Mutex
	runs *[][]lang.Unit
}

func (r recordedToy) UnitsCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.runs = append(*r.runs, units)
	return r.Toy.UnitsCommand(limit, units)
}

func (r recordedToy) FirstFailureCommand(limit func([]lang.Unit) time.Duration, units []lang.Unit) []string {
	return r.UnitsCommand(limit, units)
}

// The second pass applies a mutant in a file the edit did not change to the
// file as the project holds it (#429), as caught does.
func TestSurvivingAllTestsMutantInUnchangedFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}

	left, problem := SurvivingAllTests(toy.Toy{}, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m})

	if problem != "" || len(left) != 0 {
		t.Errorf("survivors %v, problem %q; want none: test_add catches it", left, problem)
	}
}

// DetectedBy is SurvivingAllTests with the unit that detected each
// detected mutant (#549): a lost mutant's catch is confirmed on that unit
// alone (Q89).
func TestDetectedBy(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\nsub() {\n\techo $(($1 - $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\ntest_sub() {\n\tsub 5 3\n}\n",
	})
	add := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	sub := lang.Mutant{File: "calc.toy", Line: 5, Mutator: "statement/remove", Diff: "@@ -5 +5 @@\n-\techo $(($1 - $2))\n+:\n"}

	left, by, problem := DetectedBy(toy.Toy{}, runner.LoadConfig(), root, map[string]string{"calc.toy": calc}, []lang.Mutant{add, sub})

	if problem != "" || !slices.Equal(left, []lang.Mutant{sub}) || len(by) != 1 || by[add] != (lang.UnitID{".", "test_add"}) {
		t.Errorf("survivors %v, detected by %v, problem %q; want sub, and add by test_add", left, by, problem)
	}
}

// noMap is toy whose coverage map run fails.
type noMap struct{ toy.Toy }

func (noMap) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
}

// A coverage map that fails is DetectedBy's problem: no mutant is judged.
func TestDetectedByMapFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"})

	left, by, problem := DetectedBy(noMap{}, runner.LoadConfig(), root, nil, []lang.Mutant{{File: "calc.toy", Line: 2}})

	if problem == "" || left != nil || by != nil {
		t.Errorf("survivors %v, detected by %v, problem %q; want a problem and nothing judged", left, by, problem)
	}
}

// A mutant whose run has a problem, here a diff that does not apply, is
// DetectedBy's problem: no mutant is judged.
func TestDetectedByMutantRunProblem(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      calc,
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	astray := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 * $2))\n+:\n"}

	left, by, problem := DetectedBy(toy.Toy{}, runner.LoadConfig(), root, map[string]string{"calc.toy": calc}, []lang.Mutant{astray})

	if problem == "" || left != nil || by != nil {
		t.Errorf("survivors %v, detected by %v, problem %q; want a problem and nothing judged", left, by, problem)
	}
}

// unitsRan is toy with a fingerprint that keeps, for each run of units,
// the tests it reports: a run taken from the outcome store reports none.
type unitsRan struct {
	fingerprinted
	mu   *sync.Mutex
	runs *[][]string
}

func (u unitsRan) UnitResults(stdout []byte) map[lang.UnitID]bool {
	results := u.Toy.UnitResults(stdout)
	var tests []string
	for unit := range results {
		tests = append(tests, unit[1])
	}
	slices.Sort(tests)
	u.mu.Lock()
	defer u.mu.Unlock()
	*u.runs = append(*u.runs, tests)
	return results
}

// The same second pass twice takes each run from the outcome store (#349,
// Q74): the first runs test_a and test_b together on the mutant; the next
// plans test_b, the last to detect, alone, takes the first's run of both,
// logs it as a stored run and keeps test_b as the killer (Q68). With an
// empty store the pass then runs only test_b, and after that none:
// test_b's run alone is stored.
func TestSurvivingAllTestsReusesStoredRuns(t *testing.T) {
	t.Parallel()
	calc := "add() {\n\techo $(($1 + $2))\n}\n"
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   calc,
		"a_test.toy": ". ./calc.toy\ntest_a() {\n\tadd 2 3\n}\n",
		"b_test.toy": ". ./calc.toy\ntest_b() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})
	m := lang.Mutant{File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	var runs [][]string
	l := unitsRan{mu: &sync.Mutex{}, runs: &runs}
	pass := func(store string) (ran [][]string, stored int) { // a new check's pass 2 with the outcome store in store
		t.Helper()
		runs = nil
		c := runner.LoadConfig()
		c.TestTimeout, c.Cache, c.Metrics = 60*time.Second, store, filepath.Join(t.TempDir(), "metrics.jsonl")
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		left, problem := SurvivingAllTests(l, c, root, map[string]string{"calc.toy": calc}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none: test_b detects the mutant", left, problem)
		}
		f, err := os.Open(c.Metrics)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		for d := json.NewDecoder(f); d.More(); {
			var rec struct{ Msg string }
			if err := d.Decode(&rec); err != nil {
				t.Fatal(err)
			}
			if rec.Msg == "stored run" {
				stored++
			}
		}
		return runs, stored
	}
	store := t.TempDir()
	if first, _ := pass(store); !slices.EqualFunc(first, [][]string{{"test_a", "test_b"}}, slices.Equal) {
		t.Fatalf("first pass ran %v, want test_a and test_b together", first)
	}

	second, stored := pass(store)

	if len(second) != 0 || stored == 0 {
		t.Errorf("second pass ran %v and logged %d stored runs, want none run and a stored run", second, stored)
	}
	empty := t.TempDir()
	if got, _ := pass(empty); !slices.EqualFunc(got, [][]string{{"test_b"}}, slices.Equal) {
		t.Errorf("pass with an empty store ran %v, want only test_b, kept as the killer by the stored run", got)
	}
	if got, _ := pass(empty); len(got) != 0 {
		t.Errorf("pass after it ran %v, want none: test_b's run alone is stored", got)
	}
}

// failingTool is toy whose mutation tool fails.
type failingTool struct{ toy.Toy }

func (failingTool) Mutation(string, []string) ([]string, string) {
	return []string{"sh", "-c", "exit 1"}, "report"
}

// A mutation run that fails is a problem, never a pass without survivors.
func TestSurvivorsMutationRunFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"calc.toy":      "add() {\n\techo $(($1 + $2))\n}\n",
		"calc_test.toy": ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
	})

	left, problem := SurvivorsWith(toy.Toy{}, failingTool{}, runner.LoadConfig(), root, nil, nil, map[string]cycle.Target{".": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem == "" {
		t.Errorf("survivors %v; want a problem: the mutation run failed", left)
	}
}

// A survivor's second pass first runs the unit that detected it in the last
// check, alone (#230, Q68): when it detects the mutant again, no other
// covering unit runs; when it does not, the hint costs one run, then the
// others run, and the store keeps the new detector. test_a runs add but
// detects nothing; test_b detects the mutant. The plan and the store are
// unit-tested in covcache; this is their wiring.
func TestSurvivingAllTestsRunsLastDetectingUnitFirst(t *testing.T) {
	t.Parallel()
	weak := func(test string) string {
		return ". ./calc.toy\n" + test + "() {\n\tadd 2 3\n}\n"
	}
	strong := func(test string) string {
		return ". ./calc.toy\n" + test + "() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"calc.toy":   "add() {\n\techo $(($1 + $2))\n}\n",
		"a_test.toy": weak("test_a"),
		"b_test.toy": strong("test_b"),
	})
	m := lang.Mutant{ID: "add-gone", File: "calc.toy", Line: 2, Mutator: "statement/remove", Diff: "@@ -2 +2 @@\n-\techo $(($1 + $2))\n+:\n"}
	var runs [][]lang.Unit
	l := recordedToy{mu: &sync.Mutex{}, runs: &runs}
	check := func() [][]string {
		t.Helper()
		runs = nil
		left, problem := SurvivingAllTests(l, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none", left, problem)
		}
		var tests [][]string
		for _, units := range runs {
			var names []string
			for _, u := range units {
				names = append(names, u.Test)
			}
			tests = append(tests, slices.Sorted(slices.Values(names)))
		}
		return tests
	}

	first := check()
	second := check()
	fixture.WriteFile(t, filepath.Join(root, "a_test.toy"), strong("test_a"))
	fixture.WriteFile(t, filepath.Join(root, "b_test.toy"), weak("test_b"))
	wrongHint := check()

	if want := [][]string{{"test_a", "test_b"}}; !slices.EqualFunc(first, want, slices.Equal) {
		t.Errorf("first check ran %v, want %v: no hint yet", first, want)
	}
	if want := [][]string{{"test_b"}}; !slices.EqualFunc(second, want, slices.Equal) {
		t.Errorf("second check ran %v, want %v: test_b, the last to detect the mutant, alone", second, want)
	}
	if want := [][]string{{"test_b"}, {"test_a"}}; !slices.EqualFunc(wrongHint, want, slices.Equal) {
		t.Errorf("check with a wrong hint ran %v, want %v: the hint, then the others", wrongHint, want)
	}
	if got, want := covcache.LoadKillers(root)[m.ID], (lang.UnitID{".", "test_a"}); got != want {
		t.Errorf("killer %v, want %v, the new detector", got, want)
	}
}
