package testedit

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
	"github.com/s0enke/todd/internal/runner"
)

// Covered mutates the whole package (nil), with no coverage run, for an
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

			funcs, problem := Covered(golang.Go{}, runner.Config{}, root, ".", c.file, c.content)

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

	funcs, problem := Covered(mapFails{}, runner.LoadConfig(), root, ".", "calc_test.go", edit)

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
	if funcs, problem := Covered(mapFails{}, runner.LoadConfig(), root, ".", "helpers_test.go", weak); problem == "" {
		t.Errorf("got %v and no problem; want one: the coverage map failed", funcs)
	}
	funcs, problem := Covered(golang.Go{}, runner.LoadConfig(), root, ".", "helpers_test.go", weak)

	if problem != "" || !slices.Equal(funcs, []string{"Add"}) {
		t.Errorf("got %v, problem %q; want [Add]: what TestAdd, which ran eq, ran", funcs, problem)
	}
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

	_, problem := Covered(slowCoverage{}, c, root, ".", "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Fatal(\"want 3\")\n\t}\n}\n")

	if want := "the coverage run took longer than TODD_TEST_TIMEOUT (4m0s)"; problem != want {
		t.Errorf("got %q, want %q", problem, want)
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
			root := fixture.Committed(t, map[string]string{
				"go.mod":        "module example.com/calc\n\ngo 1.24\n",
				"calc.go":       "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\tslack := 0\n\treturn a - b + slack\n}\n\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n",
				"slack_test.go": slackTest("0", "want 0") + c.extra,
				"calc_test.go":  tests,
			})

			funcs, problem := Covered(golang.Go{}, runner.LoadConfig(), root, ".", "slack_test.go", slackTest("100", "want zero")+c.extra)

			if problem != "" || !slices.Equal(funcs, c.want) {
				t.Errorf("got %v, problem %q; want %v", funcs, problem, c.want)
			}
		})
	}
}

// mapFails is Go whose coverage map can't be read.
type mapFails struct{ golang.Go }

func (mapFails) ParseUnits([]byte) (lang.CoverageMap, error) {
	return lang.CoverageMap{}, errors.ErrUnsupported
}

// slowCoverage's coverage run takes 5 s.
type slowCoverage struct{ golang.Go }

func (slowCoverage) Coverage(string, []string) ([]string, string) {
	return []string{"sleep", "5"}, "cover.out"
}

// profiled is Go whose coverage run writes profile and records the tests it
// runs in tests, and whose coverage map is cov.
type profiled struct {
	golang.Go
	profile, cov string
	tests        *[]string
}

func (p profiled) Coverage(_ string, tests []string) ([]string, string) {
	*p.tests = tests
	return []string{"sh", "-c", `printf %s "$1" > .todd-cover.out`, "sh", p.profile}, ".todd-cover.out"
}

func (p profiled) Units(time.Duration, []lang.Unit) *lang.Analysis {
	return &lang.Analysis{Argv: []string{"sh", "-c", `printf %s "$1"`, "sh", p.cov}}
}

// Changed tests that ran none of the package's code cover none of its
// functions (#484): an empty list, not nil, which is the whole package.
func TestCoveredNone(t *testing.T) {
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n",
		"calc_test.go": "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n",
	})
	var tests []string

	funcs, problem := Covered(profiled{profile: "mode: set\n", tests: &tests}, runner.LoadConfig(), root, ".", "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { t.Log() }\n")

	if problem != "" || funcs == nil || len(funcs) != 0 {
		t.Errorf("got %#v, problem %q; want none, not nil", funcs, problem)
	}
}

// The coverage run names the changed tests sorted: the same edit, the same
// command (#347).
func TestCoveredSortsTests(t *testing.T) {
	var old, edit string
	for _, name := range []string{"TestE", "TestD", "TestC", "TestB", "TestA"} {
		old += "\nfunc " + name + "(t *testing.T) {}\n"
		edit += "\nfunc " + name + "(t *testing.T) { t.Log() }\n"
	}
	head := "package calc\n\nimport \"testing\"\n"
	root := fixture.Committed(t, map[string]string{"go.mod": "module example.com/calc\n\ngo 1.24\n", "calc_test.go": head + old})
	var tests []string

	_, problem := Covered(profiled{profile: "mode: set\n", tests: &tests}, runner.LoadConfig(), root, ".", "calc_test.go", head+edit)

	if want := []string{"TestA", "TestB", "TestC", "TestD", "TestE"}; problem != "" || !slices.Equal(tests, want) {
		t.Errorf("ran %v, problem %q; want %v", tests, problem, want)
	}
}

// A changed helper of one line reaches the tests that ran it (#298), as a
// longer one does: TestSub runs two, TestAdd does not.
func TestCoveredChangedOneLineHelper(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	tests := func(two string) string {
		return "package calc\n\nimport \"testing\"\n\nfunc two() int { return " + two + " }\n\nfunc TestAdd(t *testing.T) {\n\t_ = Add(1, 2)\n}\n\nfunc TestSub(t *testing.T) {\n\t_ = Sub(3, two())\n}\n"
	}
	root := fixture.Committed(t, map[string]string{
		"go.mod":       "module example.com/calc\n\ngo 1.24\n",
		"calc.go":      "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n",
		"calc_test.go": tests("2"),
	})
	cov := `{"Units":[{"Package":"example.com/calc","Test":"TestAdd","Ran":[{"File":"calc.go","From":3,"To":5}]},` +
		`{"Package":"example.com/calc","Test":"TestSub","Ran":[{"File":"calc.go","From":7,"To":9},{"File":"calc_test.go","From":5,"To":5}]}],"Packages":{"example.com/calc":"."}}`
	var ran []string

	_, problem := Covered(profiled{profile: "mode: set\n", cov: cov, tests: &ran}, runner.LoadConfig(), root, ".", "calc_test.go", tests("1 + 1"))

	if problem != "" || !slices.Equal(ran, []string{"TestSub"}) {
		t.Errorf("ran %v, problem %q; want [TestSub]", ran, problem)
	}
}
