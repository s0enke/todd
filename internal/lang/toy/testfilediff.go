package toy

import (
	"errors"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/lang"
)

// TestFileDiff is the diff of two versions of a toy test file by Shape's
// functions (Q85, #1582); what is next to them is TestFileEdit's.
func (k Toy) TestFileDiff(old, new []byte) (lang.TestFileDiff, error) {
	was, _, _, twiceWas, err1 := parseTwice(old)
	now, _, _, twiceNow, err2 := parseTwice(new)
	if err := errors.Join(err1, err2); err != nil {
		return lang.TestFileDiff{}, err
	}
	if twiceWas || twiceNow {
		return lang.TestFileDiff{}, errors.New("toy: a test is declared twice")
	}
	e, _ := k.TestFileEdit(old, new) // both parse
	if e.Other {
		return lang.TestFileDiff{Whole: true}, nil
	}
	d := lang.TestFileDiff{Decls: e.Decls}
	for _, name := range slices.Sorted(maps.Keys(was)) {
		f, kept := now[name]
		change := lang.Same
		switch {
		case !kept:
			change = lang.Deleted
		case f.Body != was[name].Body:
			change = lang.Changed
		}
		d.Funcs = append(d.Funcs, lang.FuncChange{Name: name, Test: isTest(name), Change: change, From: was[name].From, To: was[name].To})
	}
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if _, kept := was[name]; !kept {
			d.Funcs = append(d.Funcs, lang.FuncChange{Name: name, Test: isTest(name), Change: lang.Added})
		}
	}
	return d, nil
}
