package runner

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/s0enke/todd/internal/fixture"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/lang/toy/toytest"
	"github.com/s0enke/todd/internal/testrun"
)

// The hit line of the package pass counts each package once: it is another
// clone's if one of its passes is, and a stored fail does not count (#2084).
func TestThePackagePassCountsTheClones(t *testing.T) {
	files := map[string]string{"calc.toy": "add() {\n\techo $(($1 + $2))\n}\n"}
	asking, other := fixture.Committed(t, files), fixture.Committed(t, files)
	cov := lang.CoverageMap{Units: []lang.Unit{{Package: "p", Test: "a"}, {Package: "p", Test: "b"}, {Package: "q", Test: "c"}}}
	pa, pb, qc := lang.UnitID{"p", "a"}, lang.UnitID{"p", "b"}, lang.UnitID{"q", "c"}
	for _, tc := range []struct {
		name        string
		own, others map[lang.UnitID]bool
		want        string // hits, own_clone, other_clone
	}{
		{"its own", map[lang.UnitID]bool{pa: true, pb: true}, nil, "1 1 <nil>"},
		{"another clone's", nil, map[lang.UnitID]bool{pa: true, pb: true}, "1 <nil> 1"},
		{"one pass of each", map[lang.UnitID]bool{pa: true}, map[lang.UnitID]bool{pb: true}, "1 <nil> 1"},
		{"its own pass and a fail of another clone", map[lang.UnitID]bool{pa: true}, map[lang.UnitID]bool{pb: false}, "1 1 <nil>"},
		{"a package of each", map[lang.UnitID]bool{pa: true}, map[lang.UnitID]bool{qc: true}, "2 1 1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := t.TempDir()
			config := func(root string) Config {
				c := WithRoot(ConfigFrom([]string{"TODD_CACHE=" + cache}), root)
				c.Project = "one:"
				c.Outcomes = &OutcomeCache{Lang: toytest.AskedUnits{}, Root: root}
				return c
			}
			putResults(git.Adapter{}, config(asking), nil, tc.own, "")
			putResults(git.Adapter{}, config(other), nil, tc.others, "")
			c := config(asking)
			c.Metrics = filepath.Join(t.TempDir(), "metrics.jsonl")

			Passes(git.Adapter{}, c).Passes(testrun.PassesQ{Root: asking, Units: []lang.Unit{{Package: "p"}, {Package: "q"}}, Tests: cov.Units})

			var got []string
			for _, rec := range toytest.Records(t, c.Metrics) {
				if rec["msg"] == "store hit" {
					got = append(got, fmt.Sprint(rec["hits"], rec["own_clone"], rec["other_clone"]))
				}
			}
			if want := []string{tc.want}; !slices.Equal(got, want) {
				t.Errorf("counted %q, want %q", got, want)
			}
		})
	}
}
