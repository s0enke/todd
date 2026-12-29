package mutation

import (
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/testrun/testruntest"
)

// A test that asked for a manifest's name keeps the narrow key if the
// manifest is a file or missing (#1391). If a dir has that name, the package
// keeps the whole tree's key, as for any dir a test asked for: the files in
// the dir leave the narrow key, and the dir goes with them.
func TestReachDirsOfATestThatAskedForAManifest(t *testing.T) {
	for _, tc := range []struct {
		name, file string
		narrow     bool
	}{
		{"a file", "other/toy.mod", true},
		{"missing", "other/README", true},
		{"a dir", "other/toy.mod/marker", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fixture.Committed(t, map[string]string{"calc/calc.toy": "add() {\n\t:\n}\n", tc.file: "one\n"})
			reach := map[string]bool{"calc": true}
			s := BoundSelection(testruntest.MapOf(lang.CoverageMap{
				Packages: map[string]string{"example/calc": "calc"},
				Units:    []lang.Unit{{Package: "example/calc", Test: "test_add", Read: &lang.Reads{Stats: []string{"other/toy.mod"}}}},
			}), toy.Toy{}, runner.LoadConfig(), root, nil, SelectionFacts{Reach: map[string]map[string]bool{"calc": reach}})

			if got := s.reachDirs("calc") != nil; got != tc.narrow {
				t.Errorf("a narrow key: %v, want %v", got, tc.narrow)
			}
			if !tc.narrow && !leaves(toy.Toy{}, map[string]bool{}, reach, tc.file) {
				t.Errorf("%s stays in the narrow key, so the case proves nothing", tc.file)
			}
		})
	}
}
