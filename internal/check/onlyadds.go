package check

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// onlyAdds: the edit from old to new of a test file keeps everything but its
// tests and only adds what no old test can use (#298).
func onlyAdds(l lang.Language, old, new []byte) (bool, error) {
	e, err := testFileEdit(l, old, new)
	return len(e.Helpers) == 0 && len(e.Decls) == 0 && !e.Other, err
}

// testFileEdit: what the edit from old to new of a test file changes next
// to its tests (#298). A language that can't tell compares everything but
// the tests as text.
func testFileEdit(l lang.Language, old, new []byte) (lang.TestFileEdit, error) {
	if a, ok := l.(lang.Additive); ok {
		return a.TestFileEdit(old, new)
	}
	was, err1 := l.NonTests(old)
	now, err2 := l.NonTests(new)
	return lang.TestFileEdit{Other: was != now}, errors.Join(err1, err2)
}

// reached are the tests of package pkg (units: its coverage map) that the
// edit e of file reaches besides the tests it changes (#298): those that
// ran a changed helper's lines, and those that name a changed type or const
// or ran a helper that does, in the test files of file's dir before the
// edit. whole: something that runs before every test names one.
func reached(l lang.Language, units []lang.Unit, pkg, root, file string, e lang.TestFileEdit) (tests []string, whole bool) {
	tests = covcache.Reaching(units, pkg, file, e.Helpers)
	if len(e.Decls) == 0 {
		return tests, false
	}
	dir := filepath.Dir(file)
	files := map[string][]byte{}
	entries, _ := os.ReadDir(filepath.Join(root, dir)) // file's own dir
	for _, entry := range entries {
		if f := filepath.Join(dir, entry.Name()); l.Classify(f) == lang.Test {
			files[f], _ = os.ReadFile(filepath.Join(root, f))
		}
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
