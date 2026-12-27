package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// A data set asked for by its own name beside its table, as after a change of
// a const that both use, is gone too if the table ran whole to its end
// (#2060, Q140): the proven map is saved without it. Behind a panic it is
// lost, and no proven map is saved.
func TestProvenMapWithoutAGoneDataSetAskedForByName(t *testing.T) {
	units := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}}
	asked := []lang.Unit{{Package: ".", Test: "test_tab"}, {Package: ".", Test: "test_tab/b"}}
	for _, c := range []struct {
		name  string
		cov   string
		whole []lang.UnitID
		want  []string // the tests of the proven map, none if it is not saved
	}{
		{"renamed", "pass test_tab/a\npass test_tab/renamed\n", []lang.UnitID{{".", "test_tab"}}, []string{"test_add", "test_tab/a", "test_tab/renamed"}},
		{"behind a panic", "panic test_tab/a\n", nil, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache on macOS
			root, log := toyProject(t)
			l := endedRun{wideRun{cov: c.cov, log: log}, c.whole}
			lastGreenOf(t, l, root, units)
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")

			_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, asked)

			var got []string
			for _, m := range provenIn(root) {
				for _, u := range m.Map.Units {
					got = append(got, u.Test)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, c.want) {
				t.Errorf("proven map of %q, want %q; log %+v", got, c.want, provenRows(t, conf.Metrics))
			}
		})
	}
}
