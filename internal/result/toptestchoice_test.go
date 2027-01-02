package result

import (
	"os"
	"reflect"
	"testing"

	"github.com/s0enke/todd/internal/domainevent"
	"github.com/s0enke/todd/internal/git"
	"github.com/s0enke/todd/internal/lang"
	"github.com/s0enke/todd/internal/runner"
	"github.com/s0enke/todd/internal/runwire"
)

// A proven map's answer asks for a data set as its top-level test, whole: a
// data set that the proven map does not know, such as one behind a failed
// one, runs too, as it does against the last green's map (#1768, Q140). The
// whole tests count for which map asks for the fewest.
func TestChooseAsksAProvenMapForWholeTests(t *testing.T) {
	stale := []lang.Block{{File: "calc.toy", From: 1, To: 3}}
	unit := func(test string, ran []lang.Block, failed bool) lang.Unit {
		return lang.Unit{Package: ".", Test: test, Ran: ran, Failed: failed}
	}
	for _, c := range []struct {
		name   string
		calc   string // the proven map's tree
		proven []lang.Unit
		want   []string
		choice domainevent.AffectedUnitsChosen
	}{
		{"a failed data set", toySwap, []lang.Unit{unit("tab", nil, false), unit("tab/a", nil, true), unit("tab/b", nil, false)},
			[]string{"tab"}, domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 4, Proven: []int{3}}},
		{"two passed data sets go stale", toySub, []lang.Unit{unit("tab", nil, false), unit("tab/a", stale, false), unit("tab/b", stale, false)},
			[]string{"tab"}, domainevent.AffectedUnitsChosen{Gate: "open", Picked: "proven", LastGreen: 4, Proven: []int{3}}},
		{"the whole test asks for more than the last green", toySwap, []lang.Unit{unit("tab", nil, false), unit("tab/a", nil, true), unit("tab/b", nil, false), unit("tab/c", nil, false), unit("tab/d", nil, false)},
			[]string{"ran_0", "ran_1", "ran_2", "ran_3"}, domainevent.AffectedUnitsChosen{Gate: "open", Picked: "last-green", LastGreen: 4, Proven: []int{5}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir()) // the user cache's root on macOS
			root, log := toyProject(t)
			if err := runwire.Kept.SaveHead(root, built{name: "green", calc: toyCalc, toolchain: "ours", ran: 4}.in(t, root)); err != nil {
				t.Fatal(err)
			}
			p := built{name: "proven", calc: c.calc, toolchain: "ours"}.in(t, root)
			p.Map.Units = c.proven
			if err := runwire.Kept.SaveProven(root, p); err != nil {
				t.Fatal(err)
			}
			conf := config()
			heard := hear(&conf)
			conf.Listings = &runner.Listings{}

			ch, problem := choose(runwire.Kept, git.Adapter{}, pinned{toolchain: "ours", log: log}, conf, root, map[string]string{"calc.toy": toySwap})
			defer func() { _ = os.RemoveAll(ch.dir) }()

			if problem != "" {
				t.Fatal(problem)
			}
			var units []string
			for _, u := range ch.units {
				units = append(units, u.Test)
			}
			if !reflect.DeepEqual(units, c.want) {
				t.Errorf("units %q, want %q", units, c.want)
			}
			wantChoice(t, heard, c.choice)
		})
	}
}
