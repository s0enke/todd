package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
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

			if got := addsTests(golang.Go{}, Config{}, root, c.file, c.content); got != c.want {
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
		{"a helper added", "calc_test.go", old + "\nfunc helper() {}\n", false, false},
		{"an old test removed", "calc_test.go", head + test("", "TestSub"), false, false},
		{"a new file", "sub_test.go", head + test("", "TestSub"), false, false},
		{"content that does not parse", "calc_test.go", "package", false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.go"), old)

			kept, problem := oldTestsKept(golang.Go{}, Config{}, root, c.file, c.content)

			if kept != c.want || (problem != "") != c.problem {
				t.Errorf("got %v, problem %q; want %v, a problem: %v", kept, problem, c.want, c.problem)
			}
		})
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
		{"a helper added", "calc_test.go", old + "\nfunc helper() {}\n"},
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

	targets, _ := ranTargets(golang.Go{}, root, cov, "calc_test.go", old+"\nfunc TestSub(t *testing.T) {}\n")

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
		{"a helper added", e2e("want 5", "\nfunc helper() {}\n"), map[string][]string{".": {"Add"}, "neg": {"Neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			targets, _ := ranTargets(golang.Go{}, root, cov, filepath.Join("e2e", "e2e_test.go"), c.content)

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
