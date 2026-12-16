package mutation

import (
	"maps"
	"os"
	"path/filepath"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/lang"
)

// testsMapped says whether the test files in dirs are those of the tree
// the map was made on (MapTree), with the edit's content for its file
// (#1389): else the map's units may not be what the tests run now, as a
// test that now starts a program. No map tree known: not, as the tests
// now aren't in it.
func (s Selection) testsMapped(dirs map[string]bool) bool {
	isTest := func(rel string) bool { return dirs[filepath.Dir(rel)] && s.l.Classify(rel) == lang.Test }
	now := map[string]string{}
	for d := range dirs {
		entries, _ := os.ReadDir(filepath.Join(s.root, d)) // none: the map's tests there are gone
		for _, e := range entries {
			if rel := filepath.Join(d, e.Name()); isTest(rel) {
				// a link or a dir hashes apart from Scan's: changed
				b, _ := os.ReadFile(filepath.Join(s.root, rel))
				now[rel] = covcache.FileHash(b)
			}
		}
	}
	if isTest(s.f.File) {
		now[s.f.File] = covcache.FileHash([]byte(s.f.Content))
	}
	then := maps.Clone(s.f.MapTree)
	maps.DeleteFunc(then, func(rel, _ string) bool { return !isTest(rel) })
	return maps.Equal(now, then)
}
