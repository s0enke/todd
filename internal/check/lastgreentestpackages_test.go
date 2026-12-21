package check

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/covcache"
	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang/toy"
	"github.com/s0enke/todd/internal/runner"
)

// The edit check's last green marks the test packages its map stores; with
// no map, those of a listing of HEAD's tree, whatever the working tree holds
// (Q104, #1684).
func TestLastGreenTestPackagesAreTheMapsElseHEADs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marked []string // nil: no map
		want   []string
	}{
		{"a map", []string{"other"}, []string{"other"}},
		{"no map", nil, []string{"fixture"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TODD_TEST_TIMEOUT", "60s")
			t.Setenv("TODD_EXEC", "")
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CACHE_HOME", t.TempDir())
			root := fixture.Committed(t, map[string]string{
				"calc.toy":            "add() {\n\techo $(($1 + $2))\n}\n",
				"calc_test.toy":       ". ./calc.toy\ntest_add() {\n\t[ \"$(add 2 3)\" = 5 ]\n}\n",
				"fixture/fixture.toy": "#toy:testing\nseed() {\n\techo 1\n}\n",
			})
			if tc.marked != nil {
				if err := covcache.SaveHead(root, covcache.Cache{TestPackages: tc.marked}); err != nil {
					t.Fatal(err)
				}
			}
			fixture.WriteFile(t, filepath.Join(root, "fixture/fixture.toy"), "seed() {\n\techo 1\n}\n") // the working tree marks nothing

			got, problem := lastGreenTestPackages(git.Adapter{}, toy.Toy{}, toy.Toy{}, runner.LoadConfig(), root)

			if problem != "" || !slices.Equal(got, tc.want) {
				t.Errorf("got %q (problem %q), want %q", got, problem, tc.want)
			}
		})
	}
}
