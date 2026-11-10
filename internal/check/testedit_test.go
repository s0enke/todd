package check

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/testedit"
)

// A test edit only adds tests (Q58, #97) when it keeps every old test and
// everything else in the file, or makes a new file, and adds a test.
func TestAddsTests(t *testing.T) {
	test := func(name string) string { return "\nfunc " + name + "(t *testing.T) {}\n" }
	head := "package calc\n\nimport \"testing\"\n"
	old := head + test("TestAdd")
	for _, c := range []struct {
		name, file, content string
		want                bool
	}{
		{"a test appended", "calc_test.go", old + test("TestSub"), true},
		{"a new file", "sub_test.go", head + test("TestSub"), true},
		{"a blank line only", "calc_test.go", old + "\n", false},
		{"an old test changed too", "calc_test.go", head + "\nfunc TestAdd(t *testing.T) { t.Log() }\n" + test("TestSub"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.go"), old)

			if got := testedit.AddsTests(golang.Go{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// oldTestsKept: an edit to an existing test file keeps every old test as
// text, doc comment included, and everything else in the file (#94).
func TestOldTestsKept(t *testing.T) {
	test := func(doc, name string) string { return "\n" + doc + "func " + name + "(t *testing.T) {}\n" }
	head := "package calc\n\nimport \"testing\"\n"
	old := head + test("//go:noinline\n", "TestAdd")
	for _, c := range []struct {
		name, file, content string
		want, problem       bool
	}{
		{"a test appended", "calc_test.go", old + test("", "TestSub"), true, false},
		{"an old test's directive removed", "calc_test.go", head + test("", "TestAdd") + test("", "TestSub"), false, false},
		{"a helper added (#298)", "calc_test.go", old + "\nfunc helper() {}\n", true, false},
		{"a var added", "calc_test.go", old + "\nvar seed = 1\n", false, false},
		{"an old test removed", "calc_test.go", head + test("", "TestSub"), false, false},
		{"a new file", "sub_test.go", head + test("", "TestSub"), false, false},
		{"content that does not parse", "calc_test.go", "package", false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.go"), old)

			kept, problem := testedit.OldTestsKept(golang.Go{}, root, c.file, c.content)

			if kept != c.want || (problem != "") != c.problem {
				t.Errorf("got %v, problem %q; want %v, a problem: %v", kept, problem, c.want, c.problem)
			}
		})
	}
}

// textOnly is a language that can't tell an edit that only adds
// declarations (#298): only the methods of lang.Language.
type textOnly struct{ lang.Language }

// A language that can't tell compares everything but the tests as text: an
// added helper is a change.
func TestOldTestsKeptTextOnly(t *testing.T) {
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.go"), old)

	kept, problem := testedit.OldTestsKept(textOnly{golang.Go{}}, root, "calc_test.go", old+"\nfunc helper() {}\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want an added helper to be a change", kept, problem)
	}
}

// covered mutates the whole package (nil), with no coverage run, for an
// edit to more than tests (#81): a helper or a directive outside the tests
// other files' tests may use; or a new file.
func TestCoveredWholePackage(t *testing.T) {
	head := "package calc\n\nimport \"testing\"\n"
	add := "\nfunc TestAdd(t *testing.T) {}\n"
	old := head + "\n//go:embed testdata/sub.txt\nvar subWant string\n" + add
	for _, c := range []struct{ name, file, content string }{
		{"a var added", "calc_test.go", old + "\nvar seed = 1\n"},
		{"a directive changed", "calc_test.go", head + "\n//go:embed testdata/any.txt\nvar subWant string\n" + add},
		{"a new file", "sub_test.go", head + add},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.go"), old)

			funcs, problem := covered(golang.Go{}, Config{}, root, ".", c.file, c.content)

			if funcs != nil || problem != "" {
				t.Errorf("got %v, problem %q; want nil, the whole package", funcs, problem)
			}
		})
	}
}

// An edit that adds a helper type and an import next to the tests and
// changes one test mutates only what that test ran (#298), not the whole
// package. With no changed helper it needs no coverage map: one that can't
// be read changes nothing.
func TestCoveredAddedHelper(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	sub := "\nfunc TestSub(t *testing.T) {\n\t_ = Sub(3, 2)\n}\n"
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(1, 2)\n}\n" + sub,
	})
	edit := "package calc\n\nimport (\n\t\"strconv\"\n\t\"testing\"\n)\n\ntype sum struct{ n int }\n\nfunc (s sum) String() string { return strconv.Itoa(s.n) }\n" +
		"\nfunc TestAdd(t *testing.T) {\n\tif got := Add(1, 2); got != 3 {\n\t\tt.Fatal(sum{got}.String())\n\t}\n}\n" + sub

	funcs, problem := covered(mapFails{}, LoadConfig(), root, ".", "calc_test.go", edit)

	if problem != "" || !slices.Equal(funcs, []string{"Add"}) {
		t.Errorf("got %v, problem %q; want [Add]: what the changed TestAdd ran", funcs, problem)
	}
}

// A changed helper in a file without tests mutates what the tests that ran
// it ran (#298): only TestAdd uses eq, TestSub checks on its own.
func TestCoveredChangedHelper(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"helpers_test.go": "package calc\n\nimport \"testing\"\n\nfunc eq(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { eq(t, Add(1, 2), 3) }\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
	})
	weak := "package calc\n\nimport \"testing\"\n\nfunc eq(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Log(\"wrong\")\n\t}\n}\n"

	// Without the map todd can't tell which tests reach eq: a problem, not
	// a scope without them. First, before a map is stored.
	if funcs, problem := covered(mapFails{}, LoadConfig(), root, ".", "helpers_test.go", weak); problem == "" {
		t.Errorf("got %v and no problem; want one: the coverage map failed", funcs)
	}
	funcs, problem := covered(golang.Go{}, LoadConfig(), root, ".", "helpers_test.go", weak)

	if problem != "" || !slices.Equal(funcs, []string{"Add"}) {
		t.Errorf("got %v, problem %q; want [Add]: what TestAdd, which ran eq, ran", funcs, problem)
	}
}

// mapFails is Go whose coverage map can't be read.
type mapFails struct{ golang.Go }

func (mapFails) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.ErrUnsupported
}

// namesAll is Go whose name search says any test may see the names.
type namesAll struct{ golang.Go }

func (namesAll) Mentions(map[string][]byte, []string) ([]string, map[string]map[int]bool, bool, error) {
	return nil, nil, true, nil
}

// In a package without production code, a changed helper mutates what the
// tests that ran it ran (#298), not what all the package's tests ran. No
// type or const changed: it needs no name search, one that says "all
// tests" changes nothing.
func TestRanTargetsChangedHelper(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
	writeFile(t, filepath.Join(root, "neg", "neg.go"), "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n")
	e2e := func(fail string) string {
		return "package e2e\n\nimport \"testing\"\n\nfunc check(t *testing.T, ok bool) {\n\tif !ok {\n\t\tt." + fail + "(\"wrong\")\n\t}\n}\n\nfunc TestAdd(t *testing.T) { check(t, true) }\n\nfunc TestNeg(t *testing.T) {}\n"
	}
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.go"), e2e("Fatal"))
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc/e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "example.com/calc/e2e", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}, {File: "e2e/e2e_test.go", From: 6, To: 6}}},
			{Package: "example.com/calc/e2e", Test: "TestNeg", Ran: []lang.Block{{File: "neg/neg.go", From: 4, To: 4}}},
		},
	}

	targets, _ := testedit.RanTargets(namesAll{}, root, cov, filepath.Join("e2e", "e2e_test.go"), e2e("Log"))

	if len(targets) != 1 || !slices.Equal(targets["."].Funcs, []string{"Add"}) {
		t.Errorf("got %v, want only Add: what TestAdd, which ran check, ran", targets)
	}
}

// A changed const mutates what the tests that name it, or ran a helper that
// does, ran (#298), next to the changed TestSlack (Add): TestAdd names
// slack, TestMul runs near, TestSub neither; Sub's local of that name is
// production code, which can't name a test's const. If init names it, any
// test may see it: the whole package.
func TestCoveredChangedConst(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := "package calc\n\nimport \"testing\"\n\nfunc near(t *testing.T, got, want int) {\n\tif got-want > slack || want-got > slack {\n\t\tt.Fatal(\"far\")\n\t}\n}\n\n" +
		"func TestAdd(t *testing.T) {\n\tif d := Add(1, 2) - 3; d > slack || d < -slack {\n\t\tt.Fatal(\"want 3\")\n\t}\n}\n\n" +
		"func TestMul(t *testing.T) { near(t, Mul(2, 3), 6) }\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n"
	slackTest := func(slack, msg string) string {
		return "package calc\n\nimport \"testing\"\n\nconst slack = " + slack + "\n\nfunc TestSlack(t *testing.T) {\n\tif Add(0, 0) != 0 {\n\t\tt.Fatal(\"" + msg + "\")\n\t}\n}\n"
	}
	for _, c := range []struct {
		name, extra string
		want        []string
	}{
		{"named or run through a helper", "", []string{"Add", "Mul"}},
		{"init names it", "\nfunc init() { _ = slack }\n", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := committed(t, map[string]string{
				"go.mod":        "module example.com/calc\n\ngo 1.24\n",
				"calc.go":       "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\tslack := 0\n\treturn a - b + slack\n}\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n",
				"slack_test.go": slackTest("0", "want 0") + c.extra,
				"calc_test.go":  tests,
			})

			funcs, problem := covered(golang.Go{}, LoadConfig(), root, ".", "slack_test.go", slackTest("100", "want zero")+c.extra)

			if problem != "" || !slices.Equal(funcs, c.want) {
				t.Errorf("got %v, problem %q; want %v", funcs, problem, c.want)
			}
		})
	}
}

// In a package without production code, a changed const mutates what the
// tests that name it ran (#298); if init names it, what all the package's
// tests ran.
func TestRanTargetsChangedConst(t *testing.T) {
	e2e := func(slack, extra string) string {
		return "package e2e\n\nimport \"testing\"\n\nconst slack = " + slack + "\n\nfunc TestAdd(t *testing.T) { _ = slack }\n\nfunc TestNeg(t *testing.T) {}\n" + extra
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc/e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "example.com/calc/e2e", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "example.com/calc/e2e", Test: "TestNeg", Ran: []lang.Block{{File: "neg/neg.go", From: 4, To: 4}}},
		},
	}
	for _, c := range []struct {
		name, extra string
		want        map[string][]string
	}{
		{"named by one test", "", map[string][]string{".": {"Add"}}},
		{"init names it", "\nfunc init() { _ = slack }\n", map[string][]string{".": {"Add"}, "neg": {"Neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
			writeFile(t, filepath.Join(root, "neg", "neg.go"), "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n")
			writeFile(t, filepath.Join(root, "e2e", "e2e_test.go"), e2e("0", c.extra))

			targets, _ := testedit.RanTargets(golang.Go{}, root, cov, filepath.Join("e2e", "e2e_test.go"), e2e("100", c.extra))

			if len(targets) != len(c.want) {
				t.Fatalf("got %v, want %v", targets, c.want)
			}
			for dir, funcs := range c.want {
				if !slices.Equal(targets[dir].Funcs, funcs) {
					t.Errorf("%s: got %v, want %v", dir, targets[dir].Funcs, funcs)
				}
			}
		})
	}
}

// A changed const is a change, never an edit that keeps the old tests:
// they may read it (#298).
func TestOldTestsKeptConstChanged(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.go"), "package calc\n\nimport \"testing\"\n\nconst slack = 0\n\nfunc TestAdd(t *testing.T) { _ = slack }\n")

	kept, problem := testedit.OldTestsKept(golang.Go{}, root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nconst slack = 1\n\nfunc TestAdd(t *testing.T) { _ = slack }\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want a changed const to be a change", kept, problem)
	}
}

// ranTargets are the functions the tests an edit adds ran (#97), not all
// the package's tests.
func TestRanTargetsAddedTests(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n")
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "calc_test.go"), old)
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units: []lang.Unit{
			{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "example.com/calc", Test: "TestSub", Ran: []lang.Block{{File: "calc.go", From: 8, To: 8}}},
		},
	}

	targets, _ := testedit.RanTargets(golang.Go{}, root, cov, "calc_test.go", old+"\nfunc TestSub(t *testing.T) {}\n")

	if got := targets["."].Funcs; !slices.Equal(got, []string{"Sub"}) {
		t.Errorf("got %v, want [Sub]: the code the added TestSub ran", got)
	}
}

// In a package without production code, ranTargets are the functions the
// changed tests ran in other packages, by package dir (#180, #298); an
// edit to more than tests takes all the package's tests (#224).
func TestRanTargetsTestOnlyPackage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
	writeFile(t, filepath.Join(root, "neg", "neg.go"), "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n")
	e2e := func(msg, extra string) string {
		return "package e2e\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tt.Log(\"" + msg + "\")\n}\n\nfunc TestNeg(t *testing.T) {}\n" + extra
	}
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.go"), e2e("want 5", ""))
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc/e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "example.com/calc/e2e", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}}},
			{Package: "example.com/calc/e2e", Test: "TestNeg", Ran: []lang.Block{{File: "neg/neg.go", From: 4, To: 4}}},
		},
	}
	for _, c := range []struct {
		name, content string
		want          map[string][]string
	}{
		{"one test's body", e2e("want five", ""), map[string][]string{".": {"Add"}}},
		{"a helper added and one test's body (#298)", e2e("want five", "\nfunc helper() {}\n"), map[string][]string{".": {"Add"}}},
		{"a var added", e2e("want 5", "\nvar seed = 1\n"), map[string][]string{".": {"Add"}, "neg": {"Neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			targets, _ := testedit.RanTargets(golang.Go{}, root, cov, filepath.Join("e2e", "e2e_test.go"), c.content)

			if len(targets) != len(c.want) {
				t.Fatalf("got %v, want %v", targets, c.want)
			}
			for dir, funcs := range c.want {
				if !slices.Equal(targets[dir].Funcs, funcs) {
					t.Errorf("%s: got %v, want %v", dir, targets[dir].Funcs, funcs)
				}
			}
		})
	}
}

// recorded is Go that keeps the units of each run of named units.
type recorded struct {
	golang.Go
	mu   *sync.Mutex
	runs *[][]lang.Unit
}

func (r recorded) UnitsCommand(timeout string, units []lang.Unit) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	*r.runs = append(*r.runs, units)
	return r.Go.UnitsCommand(timeout, units)
}

// An edit that only adds tests runs them alone on the mutants of the code
// they ran, and the old tests only on what they detect (#445): the weak
// TestDouble, which runs Double too, never shares a run with the added
// TestTwice. The kills stay Q58's.
func TestAddedKillsRunsAddedTestsAlone(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := "package calc\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\t_ = Double(2)\n}\n"
	root := committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Double(a int) int {\n\treturn a * 2\n}\n",
		"calc_test.go": old,
	})
	var runs [][]lang.Unit
	l := recorded{mu: &sync.Mutex{}, runs: &runs}

	kills, problem := addedKills(l, LoadConfig(), root, "calc_test.go", old+"\nfunc TestTwice(t *testing.T) {\n\tif Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n")

	if problem != "" || len(kills) == 0 {
		t.Fatalf("kills %v, problem %q; want TestTwice's kills", kills, problem)
	}
	for _, units := range runs {
		if len(units) > 1 {
			t.Errorf("a run of %v: want the added test alone, the old one only on what it detects", units)
		}
	}
}

// A coverage map that fails is a problem, never a verdict without kills:
// here the project has no go.mod.
func TestAddedKillsCoverageMapFails(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := committed(t, map[string]string{"calc.go": "package calc\n"})

	kills, problem := addedKills(golang.Go{}, LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestNew(t *testing.T) {}\n")

	if problem == "" {
		t.Errorf("kills %v; want a problem: no coverage map without go.mod", kills)
	}
}
