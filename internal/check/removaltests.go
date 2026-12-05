package check

import "github.com/s0enke/todd/internal/lang"

// removalTests says whether a test edit from old to new only deletes
// inside the tests a removal broke (#1001), by name in broken: by l's
// tokens, each deleted line in a function of old is in one of them, and
// beside the tests it drops no more than what only removed tests used, as
// lang.Additive tells (an import, #484). An adapter without both says no:
// the verdict is as before.
func removalTests(l lang.Language, broken map[string]bool, old, new []byte) bool {
	d, deleter := l.(lang.Deleter)
	a, additive := l.(lang.Additive)
	if !deleter || !additive {
		return false
	}
	lines, ok := d.Deleted(old, new)
	e, err := a.TestFileEdit(old, new)
	if !ok || err != nil || len(e.Helpers) > 0 || len(e.Decls) > 0 || e.Other {
		return false
	}
	shape, _ := l.Shape(old) // one TestFileEdit read
	for name, f := range shape.Funcs {
		for n := f.From; n <= f.To; n++ {
			if lines[n] && !broken[name] {
				return false
			}
		}
	}
	return true
}
