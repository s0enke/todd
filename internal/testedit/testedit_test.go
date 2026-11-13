package testedit

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/golang"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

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

			if got := AddsTests(golang.Go{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// OldTestsKept: an edit to an existing test file keeps every old test as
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

			kept, problem := OldTestsKept(golang.Go{}, root, c.file, c.content)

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

	kept, problem := OldTestsKept(textOnly{golang.Go{}}, root, "calc_test.go", old+"\nfunc helper() {}\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want an added helper to be a change", kept, problem)
	}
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

	targets, _ := RanTargets(namesAll{}, root, cov, filepath.Join("e2e", "e2e_test.go"), e2e("Log"))

	if len(targets) != 1 || !slices.Equal(targets["."].Funcs, []string{"Add"}) {
		t.Errorf("got %v, want only Add: what TestAdd, which ran check, ran", targets)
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

			targets, _ := RanTargets(golang.Go{}, root, cov, filepath.Join("e2e", "e2e_test.go"), e2e("100", c.extra))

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

	kept, problem := OldTestsKept(golang.Go{}, root, "calc_test.go", "package calc\n\nimport \"testing\"\n\nconst slack = 1\n\nfunc TestAdd(t *testing.T) { _ = slack }\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want a changed const to be a change", kept, problem)
	}
}

// RanTargets are the functions the tests an edit adds ran (#97), not all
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

	targets, _ := RanTargets(golang.Go{}, root, cov, "calc_test.go", old+"\nfunc TestSub(t *testing.T) {}\n")

	if got := targets["."].Funcs; !slices.Equal(got, []string{"Sub"}) {
		t.Errorf("got %v, want [Sub]: the code the added TestSub ran", got)
	}
}

// In a package without production code, RanTargets are the functions the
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
			targets, _ := RanTargets(golang.Go{}, root, cov, filepath.Join("e2e", "e2e_test.go"), c.content)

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

// A changed test keeps RanTargets in every package it ran (Q56, Q71), also
// in a package with production code: only added tests stay in their own
// (Q87).
func TestRanTargetsChangedTestEveryPackage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n")
	writeFile(t, filepath.Join(root, "neg", "neg.go"), "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n")
	writeFile(t, filepath.Join(root, "calc_test.go"), "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n")
	cov := lang.CoverageMap{
		Packages: map[string]string{"example.com/calc": "."},
		Units:    []lang.Unit{{Package: "example.com/calc", Test: "TestAdd", Ran: []lang.Block{{File: "calc.go", From: 4, To: 4}, {File: "neg/neg.go", From: 4, To: 4}}}},
	}

	targets, _ := RanTargets(golang.Go{}, root, cov, "calc_test.go", "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) { t.Log() }\n")

	if len(targets) != 2 || !slices.Equal(targets["."].Funcs, []string{"Add"}) || !slices.Equal(targets["neg"].Funcs, []string{"Neg"}) {
		t.Errorf("got %v, want Add in . and Neg in neg", targets)
	}
}

// AddedTargets are the functions the added tests ran in their own package
// only (Q87), a package in a subdir too; in a package without production
// code, in every package, as RanTargets (#180).
func TestAddedTargets(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.go"), "package calc\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n")
	writeFile(t, filepath.Join(root, "neg", "neg.go"), "package neg\n\nfunc Neg(a int) int {\n\treturn -a\n}\n")
	old := "package calc\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "calc_test.go"), old)
	negOld := "package neg\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "neg", "neg_test.go"), negOld)
	e2e := "package e2e\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {}\n"
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.go"), e2e)
	both := []lang.Block{{File: "calc.go", From: 8, To: 8}, {File: "neg/neg.go", From: 4, To: 4}}
	added := "\nfunc TestSub(t *testing.T) {}\n"
	for _, c := range []struct {
		name, file, content string
		ran                 []lang.Block
		want                map[string][]string
	}{
		{"its own package and another", "calc_test.go", old + added, both, map[string][]string{".": {"Sub"}}},
		{"its own package in a subdir and another", filepath.Join("neg", "neg_test.go"), negOld + added, both, map[string][]string{"neg": {"Neg"}}},
		{"only another package", "calc_test.go", old + added, []lang.Block{{File: "neg/neg.go", From: 4, To: 4}}, map[string][]string{}},
		{"a package without production code", filepath.Join("e2e", "e2e_test.go"), e2e + added, both, map[string][]string{".": {"Sub"}, "neg": {"Neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkg := map[string]string{"calc_test.go": "example.com/calc", filepath.Join("neg", "neg_test.go"): "example.com/calc/neg", filepath.Join("e2e", "e2e_test.go"): "example.com/calc/e2e"}[c.file]
			cov := lang.CoverageMap{
				Packages: map[string]string{"example.com/calc": ".", "example.com/calc/neg": "neg", "example.com/calc/e2e": "e2e"},
				Units:    []lang.Unit{{Package: pkg, Test: "TestSub", Ran: c.ran}},
			}

			targets, _ := AddedTargets(golang.Go{}, root, cov, c.file, c.content)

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
