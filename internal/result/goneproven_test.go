package result

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/s0enke/todd/internal/covermap"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runwire"
)

// A package run whole need not report a test that the tree no longer has
// (Q140): the run is complete, and the proven map does not have the test.
func TestProvenMapWithoutTheTestsGoneFromTheTree(t *testing.T) {
	add, more, other := lang.Unit{Package: ".", Test: "test_add"}, lang.Unit{Package: ".", Test: "test_more"}, lang.Unit{Package: "other", Test: "test_other"}
	for _, c := range []struct {
		name  string
		gone  string // the test file that is removed
		units []lang.Unit
		cov   string
		want  map[lang.UnitID]bool
	}{
		{"a test of a package", "more_test.toy", []lang.Unit{{Package: "."}}, "pass test_add\n", map[lang.UnitID]bool{{".", "test_add"}: true, {"other", "test_other"}: true}},
		{"a package", "other/other_test.toy", []lang.Unit{add, {Package: "other"}}, "pass test_add\n", map[lang.UnitID]bool{{".", "test_add"}: true, {".", "test_more"}: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			if err := os.Mkdir(filepath.Join(root, "other"), 0o755); err != nil {
				t.Fatal(err)
			}
			for file, test := range map[string]string{"more_test.toy": "test_more", "other/other_test.toy": "test_other"} {
				if err := os.WriteFile(filepath.Join(root, file), []byte(test+"() {\n\t:\n}\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			l := wideRun{cov: c.cov, log: log}
			lastGreenOf(t, l, root, []lang.Unit{add, more, other})
			if err := os.Remove(filepath.Join(root, c.gone)); err != nil {
				t.Fatal(err)
			}

			_, _, _ = coverageRun(git.Adapter{}, l, config(), root, nil, c.units)

			proven := runwire.Kept.Proven(root)
			if len(proven) != 1 {
				t.Fatalf("%d proven maps, want 1", len(proven))
			}
			got := map[lang.UnitID]bool{}
			for _, u := range proven[0].Map.Units {
				got[lang.UnitID{u.Package, u.Test}] = !u.Failed
			}
			if !maps.Equal(got, c.want) {
				t.Errorf("units (passed) %v, want %v", got, c.want)
			}
			if _, has := proven[0].Tree.Files[c.gone]; has || proven[0].Tree.Files["calc.toy"] != covermap.FileHash([]byte(toyCalc)) {
				t.Errorf("the proven map is of the files %v, want those without %s", proven[0].Tree.Files, c.gone)
			}
		})
	}
}
