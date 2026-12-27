package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// endedRun is wideRun whose map says which tests ran whole to their end.
type endedRun struct {
	wideRun
	whole []lang.UnitID
}

func (k endedRun) ParseUnits(stdout []byte) (lang.CoverageMap, error) {
	m, err := k.wideRun.ParseUnits(stdout)
	m.Whole = k.whole
	return m, err
}

// A data set of the chosen map that has no result is gone if its test ran
// whole to its end (#2060, Q140): the proven map is saved without it. Behind
// a panic it is lost, and no proven map is saved, whatever other tests ran
// to their end.
func TestProvenMapWithoutAGoneDataSet(t *testing.T) {
	units := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}}
	table := []lang.Unit{{Package: ".", Test: "test_tab"}}
	tab := lang.UnitID{".", "test_tab"}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		cov   string
		whole []lang.UnitID
		want  []string // the tests of the proven map, none if it is not saved
	}{
		{"renamed", table, "pass test_tab/a\npass test_tab/renamed\n", []lang.UnitID{tab}, []string{"test_add", "test_tab/a", "test_tab/renamed"}},
		{"dropped, of a package", []lang.Unit{{Package: "."}}, "pass test_add\npass test_tab/a\n", []lang.UnitID{{".", "test_add"}, tab}, []string{"test_add", "test_tab/a"}},
		{"dropped, of every test", nil, "pass test_add\npass test_tab/a\n", []lang.UnitID{{".", "test_add"}, tab}, []string{"test_add", "test_tab/a"}},
		{"all dropped", table, "pass test_tab\n", []lang.UnitID{tab}, []string{"test_add", "test_tab"}},
		{"behind a panic", table, "panic test_tab/a\n", nil, nil},
		{"behind a panic, another test ended", []lang.Unit{{Package: "."}}, "pass test_add\npanic test_tab/a\n", []lang.UnitID{{".", "test_add"}}, nil},
		{"behind a panic, its namesake ended", table, "panic test_tab/a\n", []lang.UnitID{{"other", "test_tab"}}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache on macOS
			root, log := toyProject(t)
			l := endedRun{wideRun{cov: c.cov, log: log}, c.whole}
			lastGreenOf(t, l, root, units)
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")

			_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, c.units)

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
