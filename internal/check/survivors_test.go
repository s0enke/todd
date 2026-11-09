package check

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/mutation"
	"github.com/s0enke/todd/internal/runner"
	"gopkg.in/yaml.v3"
)

// Layer 2 of the test pyramid (#139): each over-implemented scenario of the
// corpus is replayed in a temp git repo, and at each step the catalogue
// denies as over-implemented, the real mutation tool must leave a mutant on
// a changed line. No binary, no test runs before and after.
func TestOverImplementedSurvivors(t *testing.T) {
	corpus := filepath.Join("..", "..", "testdata", "corpus")
	var catalogue map[string]struct {
		Languages []string
		Steps     []struct{ Expect, Cause, Pending string }
	}
	readCorpus(t, filepath.Join(corpus, "catalogue.yaml"), &catalogue)
	var ids []string
	for id, sc := range catalogue {
		if strings.HasPrefix(id, "over-implemented/") && (len(sc.Languages) == 0 || slices.Contains(sc.Languages, "go")) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			var fx struct {
				Base  string
				Files map[string]string
				Steps []struct{ File, Old, New, Append, Write string }
			}
			readCorpus(t, filepath.Join(corpus, "go", "fixtures", id+".yaml"), &fx)
			var base struct{ Files map[string]string }
			readCorpus(t, filepath.Join(corpus, "go", "base", fx.Base+".yaml"), &base)
			for name, content := range fx.Files {
				base.Files[name] = content
			}
			dir := committed(t, base.Files)
			l := golang.Go{}
			for i, step := range catalogue[id].Steps {
				ch := fx.Steps[i]
				old, _ := os.ReadFile(filepath.Join(dir, ch.File))
				content := ch.Write
				switch {
				case ch.Append != "":
					content = string(old) + ch.Append
				case ch.Old != "":
					content = strings.Replace(string(old), ch.Old, ch.New, 1)
				}
				if step.Expect == "deny" && step.Cause == "over-implemented" && step.Pending == "" {
					if n := survivorsOnChangedLines(t, l, dir, ch.File, content); n == 0 {
						t.Errorf("step %d: no mutant survives on a changed line, want at least one", i+1)
					}
				}
				if step.Expect == "allow" {
					writeFile(t, filepath.Join(dir, ch.File), content)
				}
			}
		})
	}
}

// survivorsOnChangedLines counts the mutants the mutated packages' own tests
// leave on production lines changed since HEAD, with file set to content.
func survivorsOnChangedLines(t *testing.T, l golang.Go, root, file, content string) int {
	t.Helper()
	scope, problem := cycle.ScopeOf(l, root, file, content)
	if problem != "" {
		t.Fatal(problem)
	}
	n := 0
	for pkg, target := range scope.Packages {
		names := target.Funcs
		if target.Whole {
			names = nil
		}
		survivors, problem := mutation.Set(l, runner.LoadConfig(), l.ParseSurvivors, root, pkg, map[string]string{file: content}, names)
		if problem != "" {
			t.Fatal(problem)
		}
		for m := range survivors {
			if changed, ok := scope.Lines[filepath.Clean(m.File)]; ok && (changed == nil || changed[m.Line]) {
				n++
			}
		}
	}
	return n
}

// The second pass applies a mutant in a file the edit did not change to the
// file as the project holds it (#429), as caught does.
func TestSurvivingAllTestsMutantInUnchangedFile(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})
	m := lang.Mutant{File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}

	left, problem := mutation.SurvivingAllTests(golang.Go{}, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m})

	if problem != "" || len(left) != 0 {
		t.Errorf("survivors %v, problem %q; want none: TestAdd catches it", left, problem)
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
	root := committed(t, map[string]string{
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
		c.TestTimeout, c.Cache, c.Metrics = "60s", store, filepath.Join(t.TempDir(), "metrics.jsonl")
		c.Outcomes = &runner.OutcomeCache{Lang: l, Root: root}
		left, problem := mutation.SurvivingAllTests(l, c, root, map[string]string{"calc.go": calc}, []lang.Mutant{m})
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
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(2, 3) != 5 {\n\t\tt.Fatal(\"want 5\")\n\t}\n}\n",
	})

	left, problem := mutation.Survivors(golang.Go{}, runner.LoadConfig(), root, nil, nil, map[string]cycle.Target{"missing": {Whole: true}}, func(lang.Mutant) bool { return true })

	if problem == "" {
		t.Errorf("survivors %v; want a problem: the mutation run failed", left)
	}
}

func readCorpus(t *testing.T, path string, v any) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(b, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// committed writes files into a temp dir and commits them as HEAD.
func committed(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		writeFile(t, filepath.Join(dir, name), content)
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "start"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return dir
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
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
	root := committed(t, map[string]string{
		"go.mod":      "module example.com/calc\n\ngo 1.24\n",
		"calc.go":     "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"a/a_test.go": weak("a", "TestA"),
		"b/b_test.go": strong("b", "TestB"),
	})
	m := lang.Mutant{ID: "add-sub", File: "calc.go", Line: 4, Mutator: "arithmetic/base", Diff: "@@ -4 +4 @@\n-\treturn a + b\n+\treturn a - b\n"}
	var runs [][]lang.Unit
	l := recorded{mu: &sync.Mutex{}, runs: &runs}
	check := func() [][]string {
		t.Helper()
		runs = nil
		left, problem := mutation.SurvivingAllTests(l, runner.LoadConfig(), root, map[string]string{}, []lang.Mutant{m})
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
	writeFile(t, filepath.Join(root, "a", "a_test.go"), strong("a", "TestA"))
	writeFile(t, filepath.Join(root, "b", "b_test.go"), weak("b", "TestB"))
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
