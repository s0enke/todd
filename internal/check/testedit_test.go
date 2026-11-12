package check

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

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
			fixture.WriteFile(t, filepath.Join(root, "calc_test.go"), old)

			funcs, problem := covered(golang.Go{}, runner.Config{}, root, ".", c.file, c.content)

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
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(1, 2)\n}\n" + sub,
	})
	edit := "package calc\n\nimport (\n\t\"strconv\"\n\t\"testing\"\n)\n\ntype sum struct{ n int }\n\nfunc (s sum) String() string { return strconv.Itoa(s.n) }\n" +
		"\nfunc TestAdd(t *testing.T) {\n\tif got := Add(1, 2); got != 3 {\n\t\tt.Fatal(sum{got}.String())\n\t}\n}\n" + sub

	funcs, problem := covered(mapFails{}, runner.LoadConfig(), root, ".", "calc_test.go", edit)

	if problem != "" || !slices.Equal(funcs, []string{"Add"}) {
		t.Errorf("got %v, problem %q; want [Add]: what the changed TestAdd ran", funcs, problem)
	}
}

// A changed helper in a file without tests mutates what the tests that ran
// it ran (#298): only TestAdd uses eq, TestSub checks on its own.
func TestCoveredChangedHelper(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	root := fixture.Committed(t, map[string]string{
		"go.mod":          "module example.com/calc\n\ngo 1.24\n",
		"calc.go":         "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"helpers_test.go": "package calc\n\nimport \"testing\"\n\nfunc eq(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Fatal(\"wrong\")\n\t}\n}\n",
		"calc_test.go":    "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { eq(t, Add(1, 2), 3) }\n\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 2) != 1 {\n\t\tt.Fatal(\"want 1\")\n\t}\n}\n",
	})
	weak := "package calc\n\nimport \"testing\"\n\nfunc eq(t *testing.T, got, want int) {\n\tif got != want {\n\t\tt.Log(\"wrong\")\n\t}\n}\n"

	// Without the map todd can't tell which tests reach eq: a problem, not
	// a scope without them. First, before a map is stored.
	if funcs, problem := covered(mapFails{}, runner.LoadConfig(), root, ".", "helpers_test.go", weak); problem == "" {
		t.Errorf("got %v and no problem; want one: the coverage map failed", funcs)
	}
	funcs, problem := covered(golang.Go{}, runner.LoadConfig(), root, ".", "helpers_test.go", weak)

	if problem != "" || !slices.Equal(funcs, []string{"Add"}) {
		t.Errorf("got %v, problem %q; want [Add]: what TestAdd, which ran eq, ran", funcs, problem)
	}
}

// mapFails is Go whose coverage map can't be read.
type mapFails struct{ golang.Go }

func (mapFails) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.ErrUnsupported
}

// A coverage run cut off at its limit is a problem that names the limit as
// a Go duration (#523).
func TestCoveredTimeout(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(1, 2)\n}\n",
	})
	c := runner.Config{TestTimeout: 4 * time.Minute}
	c.Until = time.Now().Add(time.Second) // the check's deadline stops it, not the 4 m

	_, problem := covered(slowCoverage{}, c, root, ".", "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(\"want 3\")\n\t}\n}\n")

	if want := "the coverage run took longer than TODD_TEST_TIMEOUT (4m0s)"; problem != want {
		t.Errorf("got %q, want %q", problem, want)
	}
}

// A test the coverage map has not timed leaves the adapter's whole mutation
// run: there is no limit to give a run of only the tests (#396).
func TestTestsRunningInUntimed(t *testing.T) {
	add := "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc.go": add})
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units:    []lang.Unit{{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 3, To: 5}}}},
	}

	got := testsRunningIn(golang.Go{}, runner.Config{}, cov, root, ".", "calc.go", strings.Replace(add, "+", "-", 1), []string{"Add"})

	if _, ok := got.(golang.Go); !ok {
		t.Errorf("got %T, want the adapter itself", got)
	}
}

// slowCoverage's coverage run takes 5 s.
type slowCoverage struct{ golang.Go }

func (slowCoverage) Coverage(string, []string) ([]string, string) {
	return []string{"sleep", "5"}, "cover.out"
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
			root := fixture.Committed(t, map[string]string{
				"go.mod":        "module example.com/calc\n\ngo 1.24\n",
				"calc.go":       "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\tslack := 0\n\treturn a - b + slack\n}\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n",
				"slack_test.go": slackTest("0", "want 0") + c.extra,
				"calc_test.go":  tests,
			})

			funcs, problem := covered(golang.Go{}, runner.LoadConfig(), root, ".", "slack_test.go", slackTest("100", "want zero")+c.extra)

			if problem != "" || !slices.Equal(funcs, c.want) {
				t.Errorf("got %v, problem %q; want %v", funcs, problem, c.want)
			}
		})
	}
}

// An edit that only adds tests runs them alone on the mutants of the code
// they ran, and the old tests only on what they detect (#445): the weak
// TestDouble, which runs Double too, never shares a run with the added
// TestTwice. The kills stay Q58's.
func TestAddedKillsRunsAddedTestsAlone(t *testing.T) {
	t.Setenv("TODD_TEST_TIMEOUT", "60s")
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	old := "package calc\n\nimport \"testing\"\n\nfunc TestDouble(t *testing.T) {\n\t_ = Double(2)\n}\n"
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Double(a int) int {\n\treturn a * 2\n}\n",
		"calc_test.go": old,
	})
	var runs [][]lang.Unit
	l := fixture.Recorded{Mu: &sync.Mutex{}, Runs: &runs}

	kills, problem := addedKills(l, runner.LoadConfig(), root, "calc_test.go", old+"\nfunc TestTwice(t *testing.T) {\n\tif Double(3) != 6 {\n\t\tt.Fatal(\"want 6\")\n\t}\n}\n")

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
	root := fixture.Committed(t, map[string]string{"calc.go": "package calc\n"})

	kills, problem := addedKills(golang.Go{}, runner.LoadConfig(), root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestNew(t *testing.T) {}\n")

	if problem == "" {
		t.Errorf("kills %v; want a problem: no coverage map without go.mod", kills)
	}
}
