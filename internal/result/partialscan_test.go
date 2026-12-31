package result

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
	"github.com/s0enke/todd/internal/staleness"
)

// relinked is unparsed for which no edit changes a declaration, as an import
// of a package that is linked already: only the bindings tell of it.
type relinked struct{ unparsed }

func (relinked) Decls([]byte) ([]lang.Decl, error) { return []lang.Decl{}, nil }

// Beside a file that does not parse the scan of the tree has no bindings, so
// the map cannot say what a changed import of a helper file breaks: the
// package of the dirty test runs whole, as without a map (#2232).
func TestStateOfAnImportBesideAFileThatDoesNotParse(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CACHE_HOME", home)
	l := relinked{}
	files := map[string]string{"helpers_test.toy": helpersFile, "other_test.toy": otherFile}
	tree := t.TempDir() // the files of the map, as a shadow copy has them: no .git
	for f, content := range files {
		fixture.WriteFile(t, filepath.Join(tree, f), content)
	}
	head, err := staleness.Scan(git.Adapter{}, tree, l)
	if err != nil {
		t.Fatal(err)
	}
	head.Bindings = lang.Bindings{}
	files["zbroken.toy"] = "broken() {\n\techo 1\n}\n" // it came after the map
	root := fixture.Committed(t, files)
	if err := runwire.Kept.SaveHead(root, covermap.Taken{Tree: head, Map: lang.CoverageMap{
		Units:    []lang.Unit{{Package: ".", Test: "test_two"}, {Package: ".", Test: "test_four"}},
		Packages: map[string]string{".": "."},
	}}); err != nil {
		t.Fatal(err)
	}

	s, problem := State(runwire.Kept, git.Adapter{}, l, config(), root, map[string]string{"helpers_test.toy": "import=bad\n" + helpersFile}, false)

	if want := map[lang.UnitID]bool{{".", "test_two"}: true, {".", "test_four"}: true}; problem != "" || !maps.Equal(s.Units, want) {
		t.Errorf("got %v %v, problem %q; want the units %v", s.Result, s.Units, problem, want)
	}
}
