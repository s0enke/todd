package testedit

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/cycle"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
)

// Changes: what the edit from old to new of a test file changes next
// to its tests (#298). A language that can't tell compares everything but
// the tests as text.
func Changes(l lang.Language, old, new []byte) (lang.TestFileEdit, error) {
	if a, ok := l.(lang.Additive); ok {
		return a.TestFileEdit(old, new)
	}
	was, err1 := l.NonTests(old)
	now, err2 := l.NonTests(new)
	return lang.TestFileEdit{Other: was != now}, errors.Join(err1, err2)
}

// OnlyAdds: the edit from old to new of a test file keeps everything but its
// tests and only adds what no old test can use (#298).
func OnlyAdds(l lang.Language, old, new []byte) (bool, error) {
	e, err := Changes(l, old, new)
	return len(e.Helpers) == 0 && len(e.Decls) == 0 && !e.Other, err
}

// Reached are the tests of package pkg (units: its coverage map) that the
// edit e of file reaches besides the tests it changes (#298): those that
// ran a changed helper's lines, and those that name a changed type or const
// or ran a helper that does, in the test files of file's dir before the
// edit. whole: something that runs before every test names one.
func Reached(l lang.Language, units []lang.Unit, pkg, root, file string, e lang.TestFileEdit) (tests []string, whole bool) {
	return reachedIn(l, units, pkg, file, e, FilesOnDisk(l, root))
}

// FilesOnDisk gives the test files of a dir below root (path -> source).
func FilesOnDisk(l lang.Language, root string) func(dir string) (map[string][]byte, error) {
	return func(dir string) (map[string][]byte, error) {
		files := map[string][]byte{}
		entries, _ := os.ReadDir(filepath.Join(root, dir))
		for _, entry := range entries {
			if f := filepath.Join(dir, entry.Name()); l.Classify(f) == lang.Test {
				files[f], _ = os.ReadFile(filepath.Join(root, f))
			}
		}
		return files, nil
	}
}

// reachedIn is Reached with the test files of file's dir as filesOf gives
// them; an error: whole, since what they name is unknown (#1864).
func reachedIn(l lang.Language, units []lang.Unit, pkg, file string, e lang.TestFileEdit, filesOf func(dir string) (map[string][]byte, error)) (tests []string, whole bool) {
	tests = covcache.Reaching(units, pkg, file, e.Helpers)
	if len(e.Decls) == 0 {
		return tests, false
	}
	files, err := filesOf(filepath.Dir(file))
	if err != nil {
		return nil, true
	}
	// Only a language that tells names them; its old files parse: their
	// tests ran.
	named, helpers, whole, _ := l.(lang.Additive).Mentions(files, e.Decls)
	if whole {
		return nil, true
	}
	tests = append(tests, named...)
	for f, lines := range helpers {
		tests = append(tests, covcache.Reaching(units, pkg, f, lines)...)
	}
	return tests, false
}

// declarer is an adapter that splits a test file's other code into
// declarations (Q90).
type declarer interface {
	Decls(src []byte) ([]lang.Decl, error)
}

// newOnlyAdds: the new test file file only adds what no old test can use,
// an import only of what the code of its dir links already (Q95, #165). A
// language that can't split it into declarations can't tell.
func newOnlyAdds(l lang.Language, root, file, content string) bool {
	d, ok := l.(declarer)
	if !ok {
		return false
	}
	used := map[string]bool{}
	entries, _ := os.ReadDir(filepath.Join(root, filepath.Dir(file))) // unlistable: nothing linked
	for _, e := range entries {
		src, _ := os.ReadFile(filepath.Join(root, filepath.Dir(file), e.Name()))
		ds, _ := d.Decls(src) // not code: none
		for _, x := range ds {
			used[x.Import] = true
		}
	}
	is, _ := d.Decls([]byte(content)) // does not parse: none, so not only adds
	return covcache.NewOnlyAdds(is, used)
}

// OldTestsKept: the edit to an existing test file keeps every old test and
// everything else in it (helpers, imports, comments) and at most adds tests
// (#94). Then no old check changed and no detected mutant can be lost;
// shared state a new test changes is left to todd ci (#102). A new file
// keeps them when it only adds what no old test can use (newOnlyAdds).
func OldTestsKept(l lang.Language, root, file, content string) (kept bool, problem string) {
	if content == runner.Removed { // a deleted file keeps none (#1222)
		return false, ""
	}
	old, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, os.ErrNotExist) {
		return newOnlyAdds(l, root, file, content), ""
	}
	if err != nil {
		return false, "todd could not read " + file + " (" + err.Error() + ")"
	}
	adds, err := OnlyAdds(l, old, []byte(content))
	if err != nil {
		return false, "todd could not read " + file + " (" + err.Error() + ")"
	}
	if !adds {
		return false, ""
	}
	was, err1 := l.Tests(old)
	now, err2 := l.Tests([]byte(content))
	if err := errors.Join(err1, err2); err != nil {
		return false, "todd could not read the tests in " + file + " (" + err.Error() + ")"
	}
	for name, src := range was {
		if now[name] != src {
			return false, ""
		}
	}
	return true, ""
}

// AddsTests: the test edit keeps every old test of the file and everything
// else in it, or makes a new file, and adds at least one test (Q58, #97).
func AddsTests(l lang.Language, root, file, content string) bool {
	old, err := os.ReadFile(filepath.Join(root, file))
	kept, _ := OldTestsKept(l, root, file, content) // a problem is not kept: no added tests, unless the file is new
	was, _ := l.Tests(old)
	now, _ := l.Tests([]byte(content))
	return (kept || errors.Is(err, os.ErrNotExist)) && len(now) > len(was)
}

// UnusedAddition: the edit to the test file file only adds test code
// (helpers, types, consts) that no test in its package names, so it runs
// nothing (#1052). The added names are searched against the dir's test
// files as they are on disk (the edited file pre-edit): the file only adds
// and no test is added or changed, so a name found there is an old use (an
// edit since the last green that already calls it), not a no-op. A non-add
// change, a changed old test, a new test, an unparsable file, or
// a Mentions error gives no add to search (empty Added) or no match, so it
// is not the shortcut.
func UnusedAddition(l lang.Language, root, file, content string) bool {
	old, _ := os.ReadFile(filepath.Join(root, file))
	e, _ := Changes(l, old, []byte(content))
	if len(e.Added) == 0 {
		return false
	}
	if kept, _ := OldTestsKept(l, root, file, content); !kept {
		return false
	}
	if AddsTests(l, root, file, content) {
		return false
	}
	dir := filepath.Dir(file)
	files := map[string][]byte{}
	entries, _ := os.ReadDir(filepath.Join(root, dir))
	for _, entry := range entries {
		if f := filepath.Join(dir, entry.Name()); l.Classify(f) == lang.Test {
			files[f], _ = os.ReadFile(filepath.Join(root, f))
		}
	}
	// len(e.Added) > 0 means l split the file into declarations, so it is a
	// lang.Additive; a language that cannot tell set Other, so Added is empty.
	tests, helpers, whole, err := l.(lang.Additive).Mentions(files, e.Added)
	return err == nil && len(tests) == 0 && len(helpers) == 0 && !whole
}

// PackageOf is the package cov.Packages maps the test file's dir to, or ""
// for a dir cov does not know.
func PackageOf(cov lang.CoverageMap, file string) string {
	var pkg string
	for p, dir := range cov.Packages {
		if dir == filepath.ToSlash(filepath.Dir(file)) || dir == filepath.ToSlash(file) { // a PHP class maps to its file
			pkg = p
		}
	}
	return pkg
}

func EditedTests(cov lang.CoverageMap, file string, root string, l lang.Language, content string) (string, []string) {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: an edit from an empty one (#1196)
	return EditedTestsFrom(cov, file, root, l, old, content)
}

// EditedTestsFrom is EditedTests against old, the file before the edit as
// the caller sees it, e.g. at the last green (#1186), instead of on disk.
func EditedTestsFrom(cov lang.CoverageMap, file string, root string, l lang.Language, old []byte, content string) (string, []string) {
	return EditedTestsIn(cov, file, l, old, content, FilesOnDisk(l, root))
}

// EditedTestsIn is EditedTestsFrom with the test files of file's dir as
// files gives them (path -> source), of which cov's lines are, instead of on
// disk (#1864). An error: all of pkg's tests.
func EditedTestsIn(cov lang.CoverageMap, file string, l lang.Language, old []byte, content string, files func(dir string) (map[string][]byte, error)) (string, []string) {
	pkg := PackageOf(cov, file)
	var tests []string
	e, err := Changes(l, old, []byte(content))
	if err != nil {
		return pkg, nil // an edit todd cannot read: all of pkg's tests
	}
	if r, ok := l.(lang.Reclassified); ok && r.Reclassified(file) && len(e.Decls) > 0 {
		// A #629 test package's types are used by tests in importing packages,
		// which Reached's one-dir search does not reach; a changed or extended
		// type there runs all of the package's own tests, not only those that
		// name it, as a whole edit does (#1069, gap #1070).
		return pkg, nil
	}
	if !e.Other {
		more, whole := reachedIn(l, cov.Units, pkg, file, e, files) // the tests a changed helper, type or const reaches (#298)
		if whole {
			return pkg, nil
		}
		tests = append([]string{}, more...) // none changed: no test, not all of pkg's (#1158)
		named, _ := l.Tests(old)
		is, _ := l.Tests([]byte(content))
		for name, src := range named {
			if is[name] != src {
				tests = append(tests, name)
			}
		}
		for name := range is {
			if _, ok := named[name]; !ok {
				tests = append(tests, name) // added (#97)
			}
		}
	}
	return pkg, tests
}

// EditedTestsSince is EditedTestsIn by the language's diff of the two
// versions, old at the last green (Q85, #1582).
func EditedTestsSince(cov lang.CoverageMap, file string, l lang.Language, old []byte, content string, files func(dir string) (map[string][]byte, error)) (string, []string) {
	pkg := PackageOf(cov, file)
	d := lang.DiffTestFile(l, old, []byte(content))
	tests, all := d.ChangedTests()
	if all {
		return pkg, nil
	}
	decls := d.ChangedDecls()
	if r, ok := l.(lang.Reclassified); ok && r.Reclassified(file) && len(decls) > 0 {
		return pkg, nil // tests of other packages use its types, as in EditedTestsIn (#1069)
	}
	reached, whole := reachedIn(l, cov.Units, pkg, file, lang.TestFileEdit{Helpers: d.ChangedHelperLines(), Decls: decls}, files)
	if whole {
		return pkg, nil
	}
	return pkg, append(append([]string{}, tests...), reached...) // none: empty, not nil (#1158)
}

// RanTargets are the functions the tests the edit changed, removed or added
// ran (#298, #97), by package dir (all its package's tests if the edit changes more
// than tests: helpers other files may use), and the sources of their files.
func RanTargets(l lang.Language, root string, cov lang.CoverageMap, file, content string) (map[string]cycle.Target, map[string]string) {
	old, _ := os.ReadFile(filepath.Join(root, file)) // a new file: an edit from an empty one (#1196)
	return RanTargetsFrom(l, root, cov, file, old, content)
}

// RanTargetsFrom is RanTargets against old, the file before the edit as the
// caller sees it (EditedTestsFrom, #1186).
func RanTargetsFrom(l lang.Language, root string, cov lang.CoverageMap, file string, old []byte, content string) (map[string]cycle.Target, map[string]string) {
	pkg, tests := EditedTestsFrom(cov, file, root, l, old, content)
	return RanTargetsOf(l, root, cov, pkg, tests)
}

// RanTargetsOf are the functions that tests of pkg ran, by package dir, and
// the sources of their files. tests nil: all of pkg's; empty: none (#1158).
func RanTargetsOf(l lang.Language, root string, cov lang.CoverageMap, pkg string, tests []string) (map[string]cycle.Target, map[string]string) {
	return RanTargetsIn(l, root, cov, pkg, tests, nil)
}

// RanTargetsIn is RanTargetsOf on the tree with edited set (path ->
// content), of which cov's lines are (#1579).
func RanTargetsIn(l lang.Language, root string, cov lang.CoverageMap, pkg string, tests []string, edited map[string]string) (map[string]cycle.Target, map[string]string) {
	targets, sources := map[string]cycle.Target{}, map[string]string{}
	for f, lines := range covcache.RanBy(cov.Units, pkg, tests) {
		if l.Classify(f) != lang.Production {
			continue // a test file the tests ran (#224): mutation mutates production code only
		}
		b, _ := os.ReadFile(filepath.Join(root, f)) // unreadable: the mutation run fails on it
		if s, ok := edited[f]; ok {
			b = []byte(s)
		}
		sources[f] = string(b)
		// nil: the whole package, for a line outside every function, e.g. in
		// the func literal of a package-level var (#1825).
		names, _ := l.ChangedFuncs(b, lines)
		dir := filepath.Dir(f)
		t := targets[dir]
		t = cycle.Target{Funcs: append(t.Funcs, names...), Whole: t.Whole || names == nil}
		if t.Whole {
			t.Funcs = nil // every function
		}
		targets[dir] = t
	}
	return targets, sources
}

// AddedTargets are the targets of a test edit that only adds tests (Q58):
// those of RanTargets in the added tests' own package dir only (Q87). A dir
// without production code (todd's root tests, e2e/, PHP's tests/) keeps all
// of them, as RanTargets (#180).
func AddedTargets(l lang.Language, root string, cov lang.CoverageMap, file, content string) (map[string]cycle.Target, map[string]string) {
	targets, sources := RanTargets(l, root, cov, file, content)
	dir := filepath.Dir(file)
	entries, _ := os.ReadDir(filepath.Join(root, dir)) // unreadable: no production code
	for _, e := range entries {
		if !e.IsDir() && l.Classify(filepath.Join(dir, e.Name())) == lang.Production {
			own := map[string]cycle.Target{}
			if t, ok := targets[dir]; ok {
				own[dir] = t
			}
			return own, sources
		}
	}
	return targets, sources
}
