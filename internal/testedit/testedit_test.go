package testedit

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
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

// toyEdit is toy whose test file edit is e, an error if the new file does
// not parse, and whose name search finds those of named the files it
// searches hold, helpers and whole (lang.Additive, canned: golang pins
// Go's own).
type toyEdit struct {
	toy.Toy
	e       lang.TestFileEdit
	named   []string
	helpers map[string]map[int]bool
	whole   bool
}

func (k toyEdit) TestFileEdit(_, new []byte) (lang.TestFileEdit, error) {
	_, err := k.NonTests(new)
	return k.e, err
}

func (k toyEdit) Mentions(files map[string][]byte, _ []string) ([]string, map[string]map[int]bool, bool, error) {
	var named []string
	for _, src := range files {
		tests, _ := k.Tests(src)
		for _, name := range k.named {
			if _, ok := tests[name]; ok {
				named = append(named, name)
			}
		}
	}
	return named, k.helpers, k.whole, nil
}

// A test edit only adds tests (Q58, #97) when it keeps every old test and
// everything else in the file, or makes a new file, and adds a test.
func TestAddsTests(t *testing.T) {
	test := func(name string) string { return name + "() {\n\t:\n}\n" }
	head := ". ./calc.toy\n"
	old := head + test("test_add")
	for _, c := range []struct {
		name, file, content string
		want                bool
	}{
		{"a test appended", "calc_test.toy", old + test("test_sub"), true},
		{"a new file", "sub_test.toy", head + test("test_sub"), true},
		{"a blank line only", "calc_test.toy", old + "\n", false},
		{"an old test changed too", "calc_test.toy", head + "test_add() {\n\ttrue\n}\n" + test("test_sub"), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.toy"), old)

			if got := AddsTests(toyEdit{}, root, c.file, c.content); got != c.want {
				t.Errorf("got %v, want %v", got, c.want)
			}
		})
	}
}

// OldTestsKept: an edit to an existing test file keeps every old test as
// text and only adds next to them what the adapter says no old test can
// use (#94, #298).
func TestOldTestsKept(t *testing.T) {
	test := func(name string) string { return name + "() {\n\t:\n}\n" }
	head := ". ./calc.toy\n"
	old := head + test("test_add")
	for _, c := range []struct {
		name, file, content string
		e                   lang.TestFileEdit
		want                bool
		problem             string // in the problem; none if ""
	}{
		{"a test appended", "calc_test.toy", old + test("test_sub"), lang.TestFileEdit{}, true, ""},
		{"a helper added (#298)", "calc_test.toy", old + test("helper"), lang.TestFileEdit{}, true, ""},
		{"a var added", "calc_test.toy", old + "seed=1\n", lang.TestFileEdit{Other: true}, false, ""},
		{"an old test changed", "calc_test.toy", head + "test_add() {\n\ttrue\n}\n" + test("test_sub"), lang.TestFileEdit{}, false, ""},
		{"an old test removed", "calc_test.toy", head + test("test_sub"), lang.TestFileEdit{}, false, ""},
		{"a new file", "sub_test.toy", head + test("test_sub"), lang.TestFileEdit{}, false, ""},
		{"an old file that can't be read", "dir_test.toy", old, lang.TestFileEdit{}, false, "todd could not read dir_test.toy ("},
		{"content that does not parse", "calc_test.toy", "test_add() {\n", lang.TestFileEdit{}, false, "todd could not read calc_test.toy ("},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc_test.toy"), old)
			if err := os.Mkdir(filepath.Join(root, "dir_test.toy"), 0o755); err != nil {
				t.Fatal(err)
			}

			kept, problem := OldTestsKept(toyEdit{e: c.e}, root, c.file, c.content)

			if kept != c.want || (problem == "") != (c.problem == "") || !strings.Contains(problem, c.problem) {
				t.Errorf("got %v, problem %q; want %v, problem %q", kept, problem, c.want, c.problem)
			}
		})
	}
}

// An adapter that reads an edit it can't read the tests of: a problem
// that says so.
func TestOldTestsKeptTestsUnreadable(t *testing.T) {
	old := ". ./calc.toy\ntest_add() {\n\t:\n}\n"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.toy"), old)

	_, problem := OldTestsKept(scriptedEdit{Language: toy.Toy{}}, root, "calc_test.toy", "test_add() {\n")

	if !strings.Contains(problem, "todd could not read the tests in calc_test.toy (") {
		t.Errorf("problem %q, want the tests' read", problem)
	}
}

// textOnly is a language that can't tell an edit that only adds
// declarations (#298): only the methods of lang.Language.
type textOnly struct{ lang.Language }

// A language that can't tell compares everything but the tests as text: an
// added helper is a change.
func TestOldTestsKeptTextOnly(t *testing.T) {
	old := ". ./calc.toy\ntest_add() {\n\t:\n}\n"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.toy"), old)

	kept, problem := OldTestsKept(textOnly{toyEdit{}}, root, "calc_test.toy", old+"helper() {\n\t:\n}\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want an added helper to be a change", kept, problem)
	}
}

// toyCalc and toyNeg are toy packages of add and of neg.
const (
	toyCalc = "add() {\n\techo $(($1 + $2))\n}\n"
	toyNeg  = "neg() {\n\techo $((-$1))\n}\n"
)

// In a package without production code, a changed helper mutates what the
// tests that ran it ran (#298), not what all the package's tests ran, in
// the production files only, with their sources. No type or const
// changed: it needs no name search, one that says "all tests" changes
// nothing.
func TestRanTargetsChangedHelper(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	e2e := func(fail string) string {
		return "check() {\n\t[ \"$1\" = ok ] || " + fail + "\n}\ntest_add() {\n\tcheck ok\n}\ntest_neg() {\n\t:\n}\n"
	}
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.toy"), e2e("return 1"))
	cov := lang.CoverageMap{
		Packages: map[string]string{"e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "e2e/e2e_test.toy", From: 2, To: 2}}},
			{Package: "e2e", Test: "test_neg", Ran: []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}},
		},
	}
	k := toyEdit{e: lang.TestFileEdit{Helpers: map[int]bool{1: true, 2: true, 3: true}}, whole: true}

	for range 20 { // map order is random
		targets, sources := RanTargets(k, root, cov, filepath.Join("e2e", "e2e_test.toy"), e2e("echo wrong"))

		if len(targets) != 1 || !slices.Equal(targets["."].Funcs, []string{"add"}) || !maps.Equal(sources, map[string]string{"calc.toy": toyCalc}) {
			t.Fatalf("got %v, sources %q; want only add, of calc.toy: what test_add, which ran check, ran", targets, sources)
		}
	}
}

// In a package without production code, a changed const mutates what the
// tests that name it ran (#298); if something before every test names it,
// what all the package's tests ran.
func TestRanTargetsChangedConst(t *testing.T) {
	e2e := func(slack string) string {
		return "slack=" + slack + "\ntest_add() {\n\techo \"$slack\"\n}\ntest_neg() {\n\t:\n}\n"
	}
	cov := lang.CoverageMap{
		Packages: map[string]string{"e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: "e2e", Test: "test_neg", Ran: []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}},
		},
	}
	for _, c := range []struct {
		name  string
		whole bool
		want  map[string][]string
	}{
		{"named by one test", false, map[string][]string{".": {"add"}}},
		{"named before every test", true, map[string][]string{".": {"add"}, "neg": {"neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
			writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
			writeFile(t, filepath.Join(root, "e2e", "e2e_test.toy"), e2e("0"))
			k := toyEdit{e: lang.TestFileEdit{Decls: []string{"slack"}}, named: []string{"test_add"}, whole: c.whole}

			targets, _ := RanTargets(k, root, cov, filepath.Join("e2e", "e2e_test.toy"), e2e("100"))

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

// A changed line outside the tests is a change, never an edit that keeps
// the old tests: they may read it (#298).
func TestOldTestsKeptConstChanged(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.toy"), "slack=0\ntest_add() {\n\techo \"$slack\"\n}\n")

	kept, problem := OldTestsKept(toy.Toy{}, root, "calc_test.toy", "slack=1\ntest_add() {\n\techo \"$slack\"\n}\n")

	if kept || problem != "" {
		t.Errorf("got %v, problem %q; want a changed const to be a change", kept, problem)
	}
}

// RanTargets are the functions the tests an edit adds ran (#97), not all
// the package's tests.
func TestRanTargetsAddedTests(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc+"sub() {\n\techo $(($1 - $2))\n}\n")
	old := ". ./calc.toy\ntest_add() {\n\t:\n}\n"
	writeFile(t, filepath.Join(root, "calc_test.toy"), old)
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units: []lang.Unit{
			{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: ".", Test: "test_sub", Ran: []lang.Block{{File: "calc.toy", From: 5, To: 5}}},
		},
	}

	targets, _ := RanTargets(toy.Toy{}, root, cov, "calc_test.toy", old+"test_sub() {\n\t:\n}\n")

	if got := targets["."].Funcs; !slices.Equal(got, []string{"sub"}) {
		t.Errorf("got %v, want [sub]: the code the added test_sub ran", got)
	}
}

// reclassifiedEdit is a toyEdit whose file #629 reclassified from Production
// to Test (a test package's code).
type reclassifiedEdit struct {
	toyEdit
}

func (reclassifiedEdit) Reclassified(string) bool { return true }

// A changed or extended type in a #629 test package's file (reclassified from
// Production to Test) selects all of the package's own tests (nil), not only
// the ones that name the type: the type's users are in importing packages a
// one-dir search does not reach, so todd falls back to whole, as before #1053
// (#1069; the importer gap is #1070). An edit with no changed decl keeps its
// narrow selection: the fallback is for a Decl only.
func TestEditedTestsReclassifiedFileFallsBackToWhole(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "lt", "fake.toy"), ". ./dep.toy\n")
	writeFile(t, filepath.Join(root, "lt", "lt_test.toy"), "test_uses() {\n\t:\n}\ntest_other() {\n\t:\n}\n")
	cov := lang.CoverageMap{
		Packages: map[string]string{"lt": "lt"},
		Units:    []lang.Unit{{Package: "lt", Test: "test_uses"}, {Package: "lt", Test: "test_other"}},
	}
	for _, c := range []struct {
		name    string
		e       lang.TestFileEdit
		content string
		want    []string
	}{
		{"a type given a method falls back to all own tests", lang.TestFileEdit{Decls: []string{"fake"}}, ". ./dep.toy\nmore() {\n\t:\n}\n", nil},
		{"an added test with no changed decl keeps its narrow selection", lang.TestFileEdit{}, ". ./dep.toy\ntest_new() {\n\t:\n}\n", []string{"test_new"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			k := reclassifiedEdit{toyEdit{e: c.e, named: []string{"test_uses"}}}

			pkg, tests := EditedTests(cov, filepath.Join("lt", "fake.toy"), root, k, c.content)

			if pkg != "lt" || !slices.Equal(tests, c.want) {
				t.Errorf("got pkg %q tests %v; want lt and %v", pkg, tests, c.want)
			}
		})
	}
}

// In a package without production code, RanTargets are the functions the
// changed tests ran in other packages, by package dir (#180, #298); an
// edit to more than tests takes all the package's tests (#224).
func TestRanTargetsTestOnlyPackage(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	e2e := func(msg, extra string) string {
		return "test_add() {\n\techo \"" + msg + "\"\n}\ntest_neg() {\n\t:\n}\n" + extra
	}
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.toy"), e2e("want 5", ""))
	cov := lang.CoverageMap{
		Packages: map[string]string{"e2e": "e2e"},
		Units: []lang.Unit{
			{Package: "e2e", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}}},
			{Package: "e2e", Test: "test_neg", Ran: []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}},
		},
	}
	for _, c := range []struct {
		name, content string
		e             lang.TestFileEdit
		want          map[string][]string
	}{
		{"one test's body", e2e("want five", ""), lang.TestFileEdit{}, map[string][]string{".": {"add"}}},
		{"a helper added and one test's body (#298)", e2e("want five", "helper() {\n\t:\n}\n"), lang.TestFileEdit{}, map[string][]string{".": {"add"}}},
		{"a var added", e2e("want 5", "seed=1\n"), lang.TestFileEdit{Other: true}, map[string][]string{".": {"add"}, "neg": {"neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			targets, _ := RanTargets(toyEdit{e: c.e}, root, cov, filepath.Join("e2e", "e2e_test.toy"), c.content)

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
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc)
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	writeFile(t, filepath.Join(root, "calc_test.toy"), "test_add() {\n\t:\n}\n")
	cov := lang.CoverageMap{
		Packages: map[string]string{".": "."},
		Units:    []lang.Unit{{Package: ".", Test: "test_add", Ran: []lang.Block{{File: "calc.toy", From: 2, To: 2}, {File: "neg/neg.toy", From: 2, To: 2}}}},
	}

	targets, _ := RanTargets(toy.Toy{}, root, cov, "calc_test.toy", "test_add() {\n\ttrue\n}\n")

	if len(targets) != 2 || !slices.Equal(targets["."].Funcs, []string{"add"}) || !slices.Equal(targets["neg"].Funcs, []string{"neg"}) {
		t.Errorf("got %v, want add in . and neg in neg", targets)
	}
}

// AddedTargets are the functions the added tests ran in their own package
// only (Q87), a package in a subdir too; in a package without production
// code (a dir named like code is none), in every package, as RanTargets
// (#180).
func TestAddedTargets(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc.toy"), toyCalc+"sub() {\n\techo $(($1 - $2))\n}\n")
	writeFile(t, filepath.Join(root, "neg", "neg.toy"), toyNeg)
	old := "test_add() {\n\t:\n}\n"
	writeFile(t, filepath.Join(root, "calc_test.toy"), old)
	writeFile(t, filepath.Join(root, "neg", "neg_test.toy"), old)
	writeFile(t, filepath.Join(root, "e2e", "e2e_test.toy"), old)
	if err := os.Mkdir(filepath.Join(root, "e2e", "gen.toy"), 0o755); err != nil {
		t.Fatal(err)
	}
	both := []lang.Block{{File: "calc.toy", From: 5, To: 5}, {File: "neg/neg.toy", From: 2, To: 2}}
	added := "test_sub() {\n\t:\n}\n"
	for _, c := range []struct {
		name, file, content string
		ran                 []lang.Block
		want                map[string][]string
	}{
		{"its own package and another", "calc_test.toy", old + added, both, map[string][]string{".": {"sub"}}},
		{"its own package in a subdir and another", filepath.Join("neg", "neg_test.toy"), old + added, both, map[string][]string{"neg": {"neg"}}},
		{"only another package", "calc_test.toy", old + added, []lang.Block{{File: "neg/neg.toy", From: 2, To: 2}}, map[string][]string{}},
		{"a package without production code", filepath.Join("e2e", "e2e_test.toy"), old + added, both, map[string][]string{".": {"sub"}, "neg": {"neg"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			pkg := map[string]string{"calc_test.toy": ".", filepath.Join("neg", "neg_test.toy"): "neg", filepath.Join("e2e", "e2e_test.toy"): "e2e"}[c.file]
			cov := lang.CoverageMap{
				Packages: map[string]string{".": ".", "neg": "neg", "e2e": "e2e"},
				Units:    []lang.Unit{{Package: pkg, Test: "test_sub", Ran: c.ran}},
			}

			targets, _ := AddedTargets(toy.Toy{}, root, cov, c.file, c.content)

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

// Something that runs before every test names a changed const: the edit
// reaches all the package's tests (nil), whatever tests it changes too.
func TestEditedTestsWhole(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "calc_test.toy"), "slack=0\ntest_add() {\n\t:\n}\n")
	cov := lang.CoverageMap{Packages: map[string]string{".": "."}}
	k := toyEdit{e: lang.TestFileEdit{Decls: []string{"slack"}}, whole: true}

	pkg, tests := EditedTests(cov, "calc_test.toy", root, k, "slack=1\ntest_add() {\n\ttrue\n}\n")

	if pkg != "." || tests != nil {
		t.Errorf("got %q, %v; want ., nil: all its tests", pkg, tests)
	}
}
