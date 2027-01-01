package staleness

import (
	"errors"
	"maps"
	"slices"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/vcs"
)

// errUnsure ends the walk of ScanSince at a file that only Scan can judge.
var errUnsure = errors.New("more than tests changed")

// ScanSince is Scan for a tree under root that differs from was in tests only
// (#2361): it hashes each file, parses the test files that are new or changed,
// and takes the rest from was. ok is false if it is unsure: another file
// differs, a file of was is gone, the code outside the tests of a file of was
// changed, or todd cannot read or parse a file. The tree has no bindings: a
// changed binding of old code needs one of these differences. It is unsure too
// if l has bindings and was has none: a map from before them is built again as
// a whole (Q165).
func ScanSince(vcs vcs.VCS, root string, l Shaper, was covermap.Tree) (now covermap.Tree, ok bool) {
	if _, binds := l.(lang.Binder); binds && was.Bindings == nil {
		return now, false
	}
	now = was
	now.Files, now.Tests, now.Bindings, now.Children = map[string]string{}, map[string]covermap.TestFile{}, nil, true
	maps.Copy(now.Tests, was.Tests)
	err := walk(vcs, root, l, func(rel, hash string, kind lang.Kind, b []byte, err error) error {
		now.Files[rel] = hash
		before, had := was.Files[rel] // no hash is empty: a new file differs
		switch {
		case err != nil || hash == before:
			return err
		case kind != lang.Test:
			return errUnsure
		}
		f, err := testFile(l, b)
		if old, tested := was.Tests[rel]; had && (!tested || old.NonTests != f.NonTests) {
			return errUnsure
		}
		now.Tests[rel] = f
		return err
	})
	for f := range was.Files {
		if _, has := now.Files[f]; !has {
			return now, false
		}
	}
	return now, err == nil
}

// RunsNoneWhole says whether the change from c to now, a tree of ScanSince
// under root, leaves no package to run as a whole (#2361): StaleThrough names
// tests only. A line of a file that a copy may run unseen needs the adapter, so
// a change of such a file says no.
func RunsNoneWhole(c covermap.Taken, now covermap.Tree, root string) bool {
	stale, all := StaleThrough(c, now, root, func([]lang.Line) (map[lang.Line]lang.Stand, error) { return nil, errUnsure })
	return !all && !slices.ContainsFunc(stale, func(u lang.Unit) bool { return u.Test == "" })
}
