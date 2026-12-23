package result

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
)

// A proven map knows each test of the map it is made from (Q140): a run
// that brings no result for one it was asked for, such as a data set behind
// one that panicked, is not complete, whether a table, a package or every
// test was asked for. A later check would not ask for the lost test.
func TestNoProvenMapThatLostATest(t *testing.T) {
	units := []lang.Unit{{Package: ".", Test: "test_add"}, {Package: ".", Test: "test_tab/a"}, {Package: ".", Test: "test_tab/b"}}
	for _, c := range []struct {
		name  string
		units []lang.Unit
		cov   string
		want  provenRow
	}{
		{"of a table", []lang.Unit{{Package: ".", Test: "test_tab"}}, "fail test_tab/a\n", provenRow{Asked: 2, Ran: 1}},
		{"of a package", []lang.Unit{{Package: "."}}, "pass test_add\nfail test_tab/a\n", provenRow{Asked: 3, Ran: 2}},
		{"of every test", nil, "fail test_tab/a\npass test_tab/b\n", provenRow{Asked: 3, Ran: 2}},
		{"to a new name of its data set", []lang.Unit{{Package: ".", Test: "test_tab"}}, "pass test_tab/a\npass test_tab/renamed\n", provenRow{Asked: 2, Ran: 2}},
		{"to another package", []lang.Unit{{Package: "."}}, "pass test_add\nfail test_tab/a\npackage other\npass test_tab/b\n", provenRow{Asked: 3, Ran: 3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, log := toyProject(t)
			l := wideRun{cov: c.cov, log: log}
			lastGreenOf(t, l, root, units)
			conf := config()
			conf.Metrics = filepath.Join(t.TempDir(), "metrics")

			_, _, _ = coverageRun(git.Adapter{}, l, conf, root, map[string]string{"calc.toy": toySwap}, c.units)

			c.want.Msg, c.want.Gate, c.want.LastGreen, c.want.Why = "proven map", "open", 3, "unrun"
			if got := provenRows(t, conf.Metrics); !slices.Equal(got, []provenRow{c.want}) {
				t.Errorf("log %+v, want %+v", got, c.want)
			}
			if got := len(provenIn(root)); got != 0 {
				t.Errorf("%d proven maps, want none", got)
			}
		})
	}
}
