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
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// The second pass applies a mutant in a file the edit did not change to the
// file as the project holds it (#429), as caught does.
func TestSurvivingAllTestsMutantInUnchangedFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}

	left, problem := SurvivingAllTests(golang.Go{}, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m})

	if problem != "" || len(left) != 0 {
		t.Errorf("survivors %v, problem %q; want none: TestAdd catches it", left, problem)
	}
}

// DetectedBy is SurvivingAllTests with the unit that detected each
// detected mutant (#549): a lost mutant's catch is confirmed on that unit
// alone (Q89).
func TestDetectedBy(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n\nfunc TestSub(t *testing.T) { _ = Sub(5, 3) }\n",
	})
	add := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	sub := lang.Mutant{File: "calc.go", Line: 8, Mutator: "arithmetic/base", Diff: "@@ -8 +8 @@\n-\treturn a - b\n+\treturn a + b\n"}

	left, by, problem := DetectedBy(golang.Go{}, runner.LoadConfig(), root, map[string]string{"calc.go": calc}, []lang.Mutant{add, sub})

	if problem != "" || !slices.Equal(left, []lang.Mutant{sub}) || len(by) != 1 || by[add] != [2]string{"example.com/calc", "TestAdd"} {
		t.Errorf("survivors %v, detected by %v, problem %q; want sub, and add by TestAdd", left, by, problem)
	}
}

// noMap is Go whose coverage map run fails.
type noMap struct{ golang.Go }

func (noMap) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", "exit 1"}}
}

// A coverage map that fails is DetectedBy's problem: no mutant is judged.
func TestDetectedByMapFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": "package calc\n"})

	left, by, problem := DetectedBy(noMap{}, runner.LoadConfig(), root, nil, []lang.Mutant{{File: "calc.go", Line: 1}})

	if problem == "" || left != nil || by != nil {
		t.Errorf("survivors %v, detected by %v, problem %q; want a problem and nothing judged", left, by, problem)
	}
}

// A mutant whose run has a problem, here a diff that does not apply, is
// DetectedBy's problem: no mutant is judged.
func TestDetectedByMutantRunProblem(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      calc,
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	astray := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a * b\n+\treturn a - b\n"}

	left, by, problem := DetectedBy(golang.Go{}, runner.LoadConfig(), root, map[string]string{"calc.go": calc}, []lang.Mutant{astray})

	if problem == "" || left != nil || by != nil {
		t.Errorf("survivors %v, detected by %v, problem %q; want a problem and nothing judged", left, by, problem)
	}
}

// unitsRan is Go that keeps, for each run of units, the tests it reports:
// a run taken from the outcome store reports none.
type unitsRan struct {
	golang.Go
	mu   *sync.Mutex
	runs *[][]string
}

func (u unitsRan) UnitResults(stdout []byte) map[[2]string]bool {
	results := u.Go.UnitResults(stdout)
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
// Q74): the first runs TestA and TestB together on the mutant; the next
// plans TestB, the last to detect, alone, takes the first's run of both,
// logs it as a stored run and keeps TestB as the killer (Q68). With an
// empty store the pass then runs only TestB, and after that none: TestB's
// run alone is stored.
func TestSurvivingAllTestsReusesStoredRuns(t *testing.T) {
	t.Parallel()
	calc := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	test := func(pkg, name, body string) string {
		return "package " + pkg + "\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + name + "(t *testing.T) {\n" + body + "}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":      "module example.com/calc\n\ngo 1.24\n",
		"calc.go":     calc,
		"a/a_test.go": test("a", "TestA", "\t_ = calc.Add(2, 3)\n"),
		"b/b_test.go": test("b", "TestB", "\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n"),
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	var runs [][]string
	l := unitsRan{Go: golang.Go{}, mu: &sync.Mutex{}, runs: &runs}
	pass := func(store string) (ran [][]string, stored int) { // a new check's pass 2 with the outcome store in store
		t.Helper()
		runs = nil
		c := runner.LoadConfig()
		c.TestTimeout, c.Cache, c.Metrics = 60*time.Second, store, filepath.Join(t.TempDir(), "metrics.jsonl")
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		left, problem := SurvivingAllTests(l, c, root, map[string]string{"calc.go": calc}, []lang.Mutant{m})
		if problem != "" || len(left) != 0 {
			t.Fatalf("survivors %v, problem %q; want none: TestB detects the mutant", left, problem)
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
	if first, _ := pass(store); !slices.EqualFunc(first, [][]string{{"TestA", "TestB"}}, slices.Equal) {
		t.Fatalf("first pass ran %v, want TestA and TestB together", first)
	}

	second, stored := pass(store)

	if len(second) != 0 || stored == 0 {
		t.Errorf("second pass ran %v and logged %d stored runs, want none run and a stored run", second, stored)
	}
	empty := t.TempDir()
	if got, _ := pass(empty); !slices.EqualFunc(got, [][]string{{"TestB"}}, slices.Equal) {
		t.Errorf("pass with an empty store ran %v, want only TestB, kept as the killer by the stored run", got)
	}
	if got, _ := pass(empty); len(got) != 0 {
		t.Errorf("pass after it ran %v, want none: TestB's run alone is stored", got)
	}
}

// A mutation run that fails is a problem, never a pass without survivors:
// here the target package does not exist.
func TestSurvivorsMutationRunFails(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})

	left, problem := SurvivorsWith(golang.Go{}, golang.Go{}, runner.LoadConfig(), root, nil, nil, map[string]cycle.Target{"missing": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem == "" {
		t.Errorf("survivors %v; want a problem: the mutation run failed", left)
	}
}

// A survivor's second pass first runs the unit that detected it in the last
// check, alone (#230, Q68): when it detects the mutant again, no other
// covering unit runs; when it does not, the hint costs one run, then the
// others run, and the store keeps the new detector. TestA runs Add but
// detects nothing; TestB detects the mutant. The plan and the store are
// unit-tested in covcache; this is their wiring.
func TestSurvivingAllTestsRunsLastDetectingUnitFirst(t *testing.T) {
	t.Parallel()
	weak := func(pkg, test string) string {
		return "package " + pkg + "\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\t_ = calc.Add(2, 3)\n}\n"
	}
	strong := func(pkg, test string) string {
		return "package " + pkg + "\n\nimport (\n\t\"testing\"\n\n\t\"example.com/calc\"\n)\n\nfunc " + test + "(t *testing.T) {\n\tif calc.Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":      "module example.com/calc\n\ngo 1.24\n",
		"calc.go":     "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"a/a_test.go": weak("a", "TestA"),
		"b/b_test.go": strong("b", "TestB"),
	})
	m := lang.Mutant{ID: "add-sub", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	var runs [][]lang.Unit
	l := fixture.Recorded{Mu: &sync.Mutex{}, Runs: &runs}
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
	fixture.WriteFile(t, filepath.Join(root, "a", "a_test.go"), strong("a", "TestA"))
	fixture.WriteFile(t, filepath.Join(root, "b", "b_test.go"), weak("b", "TestB"))
	wrongHint := check()

	if want := [][]string{{"TestA", "TestB"}}; !slices.EqualFunc(first, want, slices.Equal) {
		t.Errorf("first check ran %v, want %v: no hint yet", first, want)
	}
	if want := [][]string{{"TestB"}}; !slices.EqualFunc(second, want, slices.Equal) {
		t.Errorf("second check ran %v, want %v: TestB, the last to detect the mutant, alone", second, want)
	}
	if want := [][]string{{"TestB"}, {"TestA"}}; !slices.EqualFunc(wrongHint, want, slices.Equal) {
		t.Errorf("check with a wrong hint ran %v, want %v: the hint, then the others", wrongHint, want)
	}
	if got, want := covcache.LoadKillers(root)[m.ID], [2]string{"example.com/calc/a", "TestA"}; got != want {
		t.Errorf("killer %v, want %v, the new detector", got, want)
	}
}
